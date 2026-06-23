// Package store 持有已捕获的会话、其外联的请求/响应体以及流式子消息。
// 第二阶段实现为纯内存，但位于 Store 接口之后，因此可按
// docs/ARCHITECTURE_REVIEW.md §G 无缝替换为
// SQLite（摘要）+ Badger/文件（blob）+ FTS5（索引），而无需修改调用方。
//
// 设计不变量：
//   - 抓包路径绝不阻塞 UI：Upsert/AppendSub 执行快速，由单一互斥锁保护；
//     权威数据在此处永不丢弃。
//   - 列表仅返回摘要；请求/响应体通过 BlobChunk 按需获取。
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
	"sync"

	"SunnyPro/src/model"
)

// Store 是引擎和桥接层使用的持久化接口。
type Store interface {
	Upsert(s *model.Session)
	Get(id int64) (*model.Session, bool)
	Page(cursor int64, limit int, f model.Filter) model.Page
	AppendSub(m model.SubMessage)
	SubPage(sessionID int64, offset, limit int) ([]model.SubMessage, int)
	PutBlob(data []byte, encoding string) *model.BlobRef
	BlobChunk(key string, offset, length int64) ([]byte, bool)
	Stats() Stats
	Clear()
}

// Stats 是状态栏使用的粗粒度快照。
type Stats struct {
	Sessions int   `json:"sessions"`
	SubMsgs  int   `json:"subMsgs"`
	Blobs    int   `json:"blobs"`
	BlobByte int64 `json:"blobBytes"`
}

// MemStore 是默认的内存 Store 实现。
type MemStore struct {
	mu       sync.RWMutex
	byID     map[int64]*model.Session
	order    []int64 // 按插入顺序排列的会话 ID（升序）
	subs     map[int64][]model.SubMessage
	blobs    map[string][]byte
	blobSeq  int64
	blobByte int64
}

// New 返回一个空的内存 store。
func New() *MemStore {
	return &MemStore{
		byID:  make(map[int64]*model.Session),
		subs:  make(map[int64][]model.SubMessage),
		blobs: make(map[string][]byte),
	}
}

// Upsert 按 ID 插入或替换会话，更新时保留列表顺序。
func (m *MemStore) Upsert(s *model.Session) {
	if s == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byID[s.ID]; !ok {
		m.order = append(m.order, s.ID)
	}
	m.byID[s.ID] = s
}

// Get 返回指向已存储会话的指针（调用方可安全读取）。
func (m *MemStore) Get(id int64) (*model.Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.byID[id]
	return s, ok
}

// Page 按 ID 游标返回最新优先、经过过滤的摘要列表。
func (m *MemStore) Page(cursor int64, limit int, f model.Filter) model.Page {
	if limit <= 0 || limit > 2000 {
		limit = 200
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 正向遍历 order 收集匹配项；最终需要最新优先，故收集后再排序。
	// order 按插入顺序升序排列（ID 唯一）。
	matched := make([]*model.Session, 0, len(m.order))
	for _, id := range m.order {
		s := m.byID[id]
		if s != nil && matchFilter(s, f) {
			matched = append(matched, s)
		}
	}
	total := len(matched)
	// 按 ID 降序排列（最新优先），保证游标分页稳定。
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID > matched[j].ID })

	items := make([]model.Summary, 0, limit)
	var next int64
	hasMore := false
	for _, s := range matched {
		if cursor > 0 && s.ID >= cursor {
			continue // cursor 为独占上界（仅返回比 cursor 更旧的记录）
		}
		if len(items) >= limit {
			hasMore = true
			break
		}
		items = append(items, s.ToSummary())
		next = s.ID
	}
	return model.Page{Items: items, Total: total, NextCursor: next, HasMore: hasMore}
}

func matchFilter(s *model.Session, f model.Filter) bool {
	if len(f.Kinds) > 0 {
		ok := false
		for _, k := range f.Kinds {
			if s.Kind == k {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if f.Method != "" && !strings.EqualFold(s.Method, f.Method) {
		return false
	}
	if f.Host != "" && !strings.Contains(strings.ToLower(s.Host), strings.ToLower(f.Host)) {
		return false
	}
	if f.StatusMin > 0 && s.Status < f.StatusMin {
		return false
	}
	if f.StatusMax > 0 && s.Status > f.StatusMax {
		return false
	}
	if f.MimeContains != "" && !strings.Contains(strings.ToLower(s.MimeType), strings.ToLower(f.MimeContains)) {
		return false
	}
	if f.Process != "" && !strings.Contains(strings.ToLower(s.ProcessName), strings.ToLower(f.Process)) {
		return false
	}
	if f.PID > 0 && s.PID != f.PID {
		return false
	}
	if f.Text != "" && !strings.Contains(strings.ToLower(s.URL), strings.ToLower(f.Text)) {
		return false
	}
	return true
}

// AppendSub 追加一条流帧并更新父会话的计数。
func (m *MemStore) AppendSub(msg model.SubMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	msg.Seq = len(m.subs[msg.SessionID])
	m.subs[msg.SessionID] = append(m.subs[msg.SessionID], msg)
	if s, ok := m.byID[msg.SessionID]; ok {
		s.SubMsgCount = len(m.subs[msg.SessionID])
	}
}

// SubPage 返回流帧的分页窗口及总条数。
func (m *MemStore) SubPage(sessionID int64, offset, limit int) ([]model.SubMessage, int) {
	if limit <= 0 || limit > 5000 {
		limit = 500
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	all := m.subs[sessionID]
	total := len(all)
	if offset < 0 {
		offset = 0
	}
	if offset >= total {
		return []model.SubMessage{}, total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	out := make([]model.SubMessage, end-offset)
	copy(out, all[offset:end])
	return out, total
}

// PutBlob 将请求/响应体字节外联存储并返回引用（为空时返回 nil）。
func (m *MemStore) PutBlob(data []byte, encoding string) *model.BlobRef {
	if len(data) == 0 {
		return nil
	}
	sum := sha256.Sum256(data)
	cp := make([]byte, len(data))
	copy(cp, data)
	m.mu.Lock()
	m.blobSeq++
	key := "b" + strconv.FormatInt(m.blobSeq, 10)
	m.blobs[key] = cp
	m.blobByte += int64(len(cp))
	m.mu.Unlock()
	return &model.BlobRef{Key: key, Size: int64(len(cp)), SHA256: hex.EncodeToString(sum[:]), Encoding: encoding}
}

// BlobChunk 返回已存储体的 [offset, offset+length) 切片。
func (m *MemStore) BlobChunk(key string, offset, length int64) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.blobs[key]
	if !ok {
		return nil, false
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= int64(len(b)) {
		return []byte{}, true
	}
	end := offset + length
	if length <= 0 || end > int64(len(b)) {
		end = int64(len(b))
	}
	out := make([]byte, end-offset)
	copy(out, b[offset:end])
	return out, true
}

// Stats 返回状态栏所需的粗粒度计数。
func (m *MemStore) Stats() Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	subs := 0
	for _, v := range m.subs {
		subs += len(v)
	}
	return Stats{Sessions: len(m.byID), SubMsgs: subs, Blobs: len(m.blobs), BlobByte: m.blobByte}
}

// Clear drops everything (used by the toolbar "clear" action).
func (m *MemStore) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byID = make(map[int64]*model.Session)
	m.order = m.order[:0]
	m.subs = make(map[int64][]model.SubMessage)
	m.blobs = make(map[string][]byte)
	m.blobByte = 0
}
