// Package eventbus decouples the (hot) capture path from the (potentially slow)
// UI. Publishers call Publish from SunnyNet callback goroutines; it only updates
// an in-memory coalescing map and returns immediately — it never blocks on the
// frontend. A background ticker flushes coalesced summaries to the sink on a
// fixed cadence (default 200ms), satisfying the "batch UI flush 100–500ms" and
// "capture core must not stall on UI" requirements in the PRD/architecture doc.
package eventbus

import (
	"context"
	"sync"
	"time"

	"sunnypro/internal/model"
)

// Sink receives a coalesced batch of changed summaries on the flush cadence.
type Sink func(batch []model.Summary)

// Hub coalesces per-session updates and flushes them in batches.
type Hub struct {
	mu       sync.Mutex
	pending  map[int64]model.Summary
	interval time.Duration
	sink     Sink
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// New creates a Hub with the given flush interval (clamped to 50–1000ms).
func New(interval time.Duration) *Hub {
	if interval < 50*time.Millisecond {
		interval = 200 * time.Millisecond
	}
	if interval > time.Second {
		interval = time.Second
	}
	return &Hub{pending: make(map[int64]model.Summary), interval: interval}
}

// SetSink registers the batch receiver (typically a Wails EventsEmit wrapper).
func (h *Hub) SetSink(s Sink) {
	h.mu.Lock()
	h.sink = s
	h.mu.Unlock()
}

// Publish records the latest summary for a session, coalescing rapid updates.
// Non-blocking and safe to call from many goroutines.
func (h *Hub) Publish(s model.Summary) {
	h.mu.Lock()
	h.pending[s.ID] = s
	h.mu.Unlock()
}

// Start launches the background flusher.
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

// Stop halts the flusher and drains any pending updates.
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
