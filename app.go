package main

import (
	"context"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"sunnypro/internal/engine"
	"sunnypro/internal/eventbus"
	"sunnypro/internal/model"
	"sunnypro/internal/store"
)

// App is the Wails-bound bridge between the Go data plane and the React/MUI UI.
// Every exported method here becomes a strongly-typed call available to the
// frontend; the frontend only ever pulls summaries/pages and chunked bodies —
// never full datasets. Incremental updates arrive via the "sessions:changed"
// event emitted in coalesced batches by the event hub.
type App struct {
	ctx    context.Context
	store  *store.MemStore
	hub    *eventbus.Hub
	engine *engine.Engine
}

// NewApp wires the store, event hub, and engine together.
func NewApp() *App {
	st := store.New()
	hub := eventbus.New(200 * time.Millisecond)
	return &App{store: st, hub: hub, engine: engine.New(st, hub)}
}

// startup saves the Wails context and starts the batched event flusher.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.hub.SetSink(func(batch []model.Summary) {
		runtime.EventsEmit(a.ctx, "sessions:changed", batch)
	})
	a.hub.Start(ctx)
}

// shutdown stops capture (restoring the system proxy) and drains the hub. This
// guarantees a clean exit never leaves the OS proxy pointing at a dead listener.
func (a *App) shutdown(ctx context.Context) {
	_ = a.engine.Stop()
	a.hub.Stop()
}

// StatusInfo is the combined engine + store snapshot for the status bar.
type StatusInfo struct {
	Running      bool        `json:"running"`
	Port         int         `json:"port"`
	ProxyEnabled bool        `json:"proxyEnabled"`
	Stats        store.Stats `json:"stats"`
}

// SubPageResult is a paged window of stream frames.
type SubPageResult struct {
	Items []model.SubMessage `json:"items"`
	Total int                `json:"total"`
}

// ---- Capture lifecycle ----

// StartCapture begins listening on the given proxy port.
func (a *App) StartCapture(port int) error { return a.engine.Start(port) }

// StopCapture stops listening and restores the system proxy if it was set.
func (a *App) StopCapture() error { return a.engine.Stop() }

// SetSystemProxy points (or unpoints) the OS proxy at our listener.
func (a *App) SetSystemProxy(on bool) error { return a.engine.SetSystemProxy(on) }

// GetStatus returns the combined engine/store status.
func (a *App) GetStatus() StatusInfo {
	s := a.engine.Status()
	return StatusInfo{Running: s.Running, Port: s.Port, ProxyEnabled: s.ProxyEnabled, Stats: a.store.Stats()}
}

// ---- Certificates (explicit, user-triggered only) ----

// InstallCert generates/installs the local root CA and returns a status string.
func (a *App) InstallCert() (string, error) { return a.engine.InstallCert() }

// ExportCert returns the root CA in PEM for manual install on other devices.
func (a *App) ExportCert() string { return string(a.engine.ExportCert()) }

// ---- Session data (paged / chunked) ----

// ListSessions returns a cursor-paginated page of summaries (newest first).
func (a *App) ListSessions(cursor int64, limit int, filter model.Filter) model.Page {
	return a.store.Page(cursor, limit, filter)
}

// GetSession returns the full record (headers + body refs) for the detail view.
func (a *App) GetSession(id int64) *model.Session {
	s, _ := a.store.Get(id)
	return s
}

// GetBody returns a [offset,offset+length) chunk of a stored body. length<=0
// returns the remainder. Bytes are base64-encoded over the bridge.
func (a *App) GetBody(key string, offset int64, length int64) []byte {
	b, _ := a.store.BlobChunk(key, offset, length)
	return b
}

// GetSubMessages returns a window of stream frames for a WS/TCP/UDP session.
func (a *App) GetSubMessages(sessionID int64, offset int, limit int) SubPageResult {
	items, total := a.store.SubPage(sessionID, offset, limit)
	return SubPageResult{Items: items, Total: total}
}

// ClearSessions empties the capture buffer (toolbar "clear").
func (a *App) ClearSessions() { a.store.Clear() }
