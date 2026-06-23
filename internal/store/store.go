// Package store holds captured sessions, their out-of-line bodies, and stream
// sub-messages. The Phase 2 implementation is in-memory but sits behind the
// Store interface so it can be swapped for SQLite(summaries)+Badger/file(blobs)
// + FTS5(index) per docs/ARCHITECTURE_REVIEW.md §G without touching callers.
//
// Design invariants:
//   - The capture path never blocks on the UI: Upsert/AppendSub are fast and
//     guarded by a single mutex; the authoritative data is never dropped here.
//   - Lists return summaries only; bodies are fetched via BlobChunk.
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
	"sync"

	"sunnypro/internal/model"
)

// Store is the persistence interface consumed by the engine and bridge.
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

// Stats is a coarse snapshot for the status bar.
type Stats struct {
	Sessions int   `json:"sessions"`
	SubMsgs  int   `json:"subMsgs"`
	Blobs    int   `json:"blobs"`
	BlobByte int64 `json:"blobBytes"`
}

// MemStore is the default in-memory Store.
type MemStore struct {
	mu       sync.RWMutex
	byID     map[int64]*model.Session
	order    []int64 // session IDs in insertion order (ascending)
	subs     map[int64][]model.SubMessage
	blobs    map[string][]byte
	blobSeq  int64
	blobByte int64
}

// New returns an empty in-memory store.
func New() *MemStore {
	return &MemStore{
		byID:  make(map[int64]*model.Session),
		subs:  make(map[int64][]model.SubMessage),
		blobs: make(map[string][]byte),
	}
}

// Upsert inserts or replaces a session by ID, preserving list order on update.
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

// Get returns a copy-safe pointer to the stored session.
func (m *MemStore) Get(id int64) (*model.Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.byID[id]
	return s, ok
}

// Page returns summaries newest-first, filtered, using an ID cursor.
func (m *MemStore) Page(cursor int64, limit int, f model.Filter) model.Page {
	if limit <= 0 || limit > 2000 {
		limit = 200
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Walk order ascending, collect matches; we want newest-first so iterate
	// from the end. order is ascending by insertion (IDs are unique ids).
	matched := make([]*model.Session, 0, len(m.order))
	for _, id := range m.order {
		s := m.byID[id]
		if s != nil && matchFilter(s, f) {
			matched = append(matched, s)
		}
	}
	total := len(matched)
	// Sort newest-first by ID for stable cursor paging.
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID > matched[j].ID })

	items := make([]model.Summary, 0, limit)
	var next int64
	hasMore := false
	for _, s := range matched {
		if cursor > 0 && s.ID >= cursor {
			continue // cursor is exclusive upper bound (older than cursor)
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

// AppendSub appends a stream frame and bumps the parent session's count.
func (m *MemStore) AppendSub(msg model.SubMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	msg.Seq = len(m.subs[msg.SessionID])
	m.subs[msg.SessionID] = append(m.subs[msg.SessionID], msg)
	if s, ok := m.byID[msg.SessionID]; ok {
		s.SubMsgCount = len(m.subs[msg.SessionID])
	}
}

// SubPage returns a window of stream frames plus the total count.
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

// PutBlob stores body bytes out-of-line and returns a reference (nil if empty).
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

// BlobChunk returns a [offset,offset+length) slice of a stored body.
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

// Stats returns coarse counts for the status bar.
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
