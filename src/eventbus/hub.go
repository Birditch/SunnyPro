// Package eventbus 将（热路径）抓包流程与（可能较慢的）UI 解耦。
// 发布者在 SunnyNet 回调 goroutine 中调用 Publish；该函数仅更新
// 内存中的合并 map 后立即返回，绝不阻塞前端。
// 后台定时器以固定节奏（默认 200ms）将合并后的摘要批量推送到 sink，
// 满足 PRD/架构文档中"批量 UI 刷新 100–500ms"及
// "抓包核心不得因 UI 停顿"的要求。
package eventbus

import (
	"context"
	"sync"
	"time"

	"SunnyPro/src/model"
)

// Sink 在每次刷新节拍时接收一批合并后的变更摘要。
type Sink func(batch []model.Summary)

// Hub 合并每个会话的更新并批量刷新。
type Hub struct {
	mu       sync.Mutex
	pending  map[int64]model.Summary
	interval time.Duration
	sink     Sink
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// New 创建一个指定刷新间隔的 Hub（区间限制在 50–1000ms）。
func New(interval time.Duration) *Hub {
	if interval < 50*time.Millisecond {
		interval = 200 * time.Millisecond
	}
	if interval > time.Second {
		interval = time.Second
	}
	return &Hub{pending: make(map[int64]model.Summary), interval: interval}
}

// SetSink 注册批量接收器（通常是 Wails EventsEmit 的包装器）。
func (h *Hub) SetSink(s Sink) {
	h.mu.Lock()
	h.sink = s
	h.mu.Unlock()
}

// Publish 记录某个会话的最新摘要，合并快速连续的更新。
// 非阻塞，可从多个 goroutine 安全调用。
func (h *Hub) Publish(s model.Summary) {
	h.mu.Lock()
	h.pending[s.ID] = s
	h.mu.Unlock()
}

// Start 启动后台刷新器。
func (h *Hub) Start(ctx context.Context) {
	ctx, h.cancel = context.WithCancel(ctx)
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		t := time.NewTicker(h.interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				h.flush() // final drain
				return
			case <-t.C:
				h.flush()
			}
		}
	}()
}

// Stop 停止刷新器并排空所有待处理的更新。
func (h *Hub) Stop() {
	if h.cancel != nil {
		h.cancel()
	}
	h.wg.Wait()
}

func (h *Hub) flush() {
	h.mu.Lock()
	if len(h.pending) == 0 || h.sink == nil {
		h.mu.Unlock()
		return
	}
	batch := make([]model.Summary, 0, len(h.pending))
	for _, s := range h.pending {
		batch = append(batch, s)
	}
	h.pending = make(map[int64]model.Summary)
	sink := h.sink
	h.mu.Unlock()
	sink(batch)
}
