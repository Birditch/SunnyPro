package main

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"SunnyPro/src/engine"
	"SunnyPro/src/eventbus"
	"SunnyPro/src/model"
	"SunnyPro/src/store"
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

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.hub.SetSink(func(batch []model.Summary) {
		runtime.EventsEmit(a.ctx, "sessions:changed", batch)
	})
	a.hub.Start(ctx)
}

func (a *App) shutdown(ctx context.Context) {
	_ = a.engine.Stop()
	a.hub.Stop()
}

// StatusInfo is the combined engine + store snapshot for the toolbar/status bar/settings.
type StatusInfo struct {
	Running      bool           `json:"running"`
	Port         int            `json:"port"`
	ProxyEnabled bool           `json:"proxyEnabled"`
	Options      engine.Options `json:"options"`
	DriverOn     bool           `json:"driverOn"`
	DriverMode   int            `json:"driverMode"`
	CaptureAll   bool           `json:"captureAll"`
	ProcessNames []string       `json:"processNames"`
	Stats        store.Stats    `json:"stats"`
}

// SubPageResult is a paged window of stream frames.
type SubPageResult struct {
	Items []model.SubMessage `json:"items"`
	Total int                `json:"total"`
}

// ---- Capture lifecycle ----

func (a *App) StartCapture(port int) error  { return a.engine.Start(port) }
func (a *App) StopCapture() error           { return a.engine.Stop() }
func (a *App) SetSystemProxy(on bool) error { return a.engine.SetSystemProxy(on) }

func (a *App) GetStatus() StatusInfo {
	s := a.engine.Status()
	return StatusInfo{
		Running: s.Running, Port: s.Port, ProxyEnabled: s.ProxyEnabled,
		Options: s.Options, DriverOn: s.DriverOn, DriverMode: s.DriverMode,
		CaptureAll: s.CaptureAll, ProcessNames: s.ProcessNames, Stats: a.store.Stats(),
	}
}

// ---- General settings ----

// ApplyOptions stores and applies the General settings (random TLS, disable
// TCP/UDP, no browser cache, SOCKS5 auth).
func (a *App) ApplyOptions(o engine.Options) { a.engine.ApplyOptions(o) }

// ---- Certificates (explicit, user-triggered only) ----

func (a *App) InstallCert() (string, error) { return a.engine.InstallCert() }

// ExportCert returns the root CA in PEM (for inline display / copy).
func (a *App) ExportCert() string { return string(a.engine.ExportCert()) }

// ExportCertToFile opens a save dialog and writes the root CA (.cer). Returns
// the saved path ("" if cancelled).
func (a *App) ExportCertToFile() (string, error) {
	pem := a.engine.ExportCert()
	if len(pem) == 0 {
		return "", errors.New("证书不可用,请先启动抓包")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出根证书",
		DefaultFilename: "SunnyPro-CA.cer",
		Filters:         []runtime.FileFilter{{DisplayName: "证书 (*.cer;*.pem)", Pattern: "*.cer;*.pem"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if err := os.WriteFile(path, pem, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// ImportRootP12 opens a file dialog to choose a P12/PFX and uses it as the root
// CA. Returns the certificate Common Name ("" if cancelled).
func (a *App) ImportRootP12(password string) (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "选择自定义根证书 (P12/PFX)",
		Filters: []runtime.FileFilter{{DisplayName: "P12/PFX (*.p12;*.pfx)", Pattern: "*.p12;*.pfx"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return a.engine.LoadRootP12(path, password)
}

// ---- Process interception / drivers ----

func (a *App) OpenDriver(mode int) error    { return a.engine.OpenDriver(mode) }
func (a *App) CloseDriver()                  { a.engine.CloseDriver() }
func (a *App) ProcessAddName(name string)    { a.engine.ProcessAddName(name) }
func (a *App) ProcessDelName(name string)    { a.engine.ProcessDelName(name) }
func (a *App) SetCaptureAllProcess(on bool)  { a.engine.SetCaptureAll(on) }

// ---- Session data (paged / chunked) ----

func (a *App) ListSessions(cursor int64, limit int, filter model.Filter) model.Page {
	return a.store.Page(cursor, limit, filter)
}

func (a *App) GetSession(id int64) *model.Session {
	s, _ := a.store.Get(id)
	return s
}

// GetBody returns a [offset,offset+length) chunk of a stored body (base64 over the bridge).
func (a *App) GetBody(key string, offset int64, length int64) []byte {
	b, _ := a.store.BlobChunk(key, offset, length)
	return b
}

func (a *App) GetSubMessages(sessionID int64, offset int, limit int) SubPageResult {
	items, total := a.store.SubPage(sessionID, offset, limit)
	return SubPageResult{Items: items, Total: total}
}

func (a *App) ClearSessions() { a.store.Clear() }
