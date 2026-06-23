package main

import (
	"context"
	"embed"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"SunnyPro/src/engine"
	"SunnyPro/src/eventbus"
	"SunnyPro/src/luadec"
	"SunnyPro/src/model"
	"SunnyPro/src/store"
)

//go:embed scripts/lua/*.lua scripts/lua/README.md
var embeddedLua embed.FS

// App 是连接 Go 数据层与 React/MUI 界面的 Wails 绑定桥接结构体。
type App struct {
	ctx    context.Context
	store  *store.MemStore
	hub    *eventbus.Hub
	engine *engine.Engine
	lua    *luadec.Engine
}

// NewApp 将存储、事件总线、引擎和 Lua 解密引擎组装在一起。
func NewApp() *App {
	st := store.New()
	hub := eventbus.New(200 * time.Millisecond)
	dir := luaScriptsDir()
	a := &App{store: st, hub: hub, engine: engine.New(st, hub), lua: luadec.New(dir)}
	a.extractExampleScripts(dir)
	return a
}

// luaScriptsDir 解析 <软件根目录>/scripts/lua 目录（与可执行文件同级），不存在时自动创建。
func luaScriptsDir() string {
	base := "."
	if exe, err := os.Executable(); err == nil {
		base = filepath.Dir(exe)
	}
	dir := filepath.Join(base, "scripts", "lua")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// extractExampleScripts 在首次运行时将内嵌的示例脚本/README 写入脚本目录，
// 不会覆盖用户已有的文件，便于用户了解脚本格式。
func (a *App) extractExampleScripts(dir string) {
	entries, err := embeddedLua.ReadDir("scripts/lua")
	if err != nil {
		return
	}
	for _, e := range entries {
		dst := filepath.Join(dir, e.Name())
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if data, err := embeddedLua.ReadFile("scripts/lua/" + e.Name()); err == nil {
			_ = os.WriteFile(dst, data, 0o644)
		}
	}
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

// StatusInfo 是引擎与存储的综合快照，用于工具栏、状态栏和设置面板。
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

// SubPageResult 是流帧数据的分页窗口。
type SubPageResult struct {
	Items []model.SubMessage `json:"items"`
	Total int                `json:"total"`
}

// ---- 抓包生命周期 ----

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

// ---- 通用设置 ----

func (a *App) ApplyOptions(o engine.Options) { a.engine.ApplyOptions(o) }

// ---- 证书管理（仅限用户主动触发）----

func (a *App) InstallCert() (string, error) { return a.engine.InstallCert() }
func (a *App) ExportCert() string           { return string(a.engine.ExportCert()) }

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

// ---- 进程拦截 / 驱动 ----

func (a *App) OpenDriver(mode int) error   { return a.engine.OpenDriver(mode) }
func (a *App) CloseDriver()                 { a.engine.CloseDriver() }
func (a *App) ProcessAddName(name string)   { a.engine.ProcessAddName(name) }
func (a *App) ProcessDelName(name string)   { a.engine.ProcessDelName(name) }
func (a *App) SetCaptureAllProcess(on bool) { a.engine.SetCaptureAll(on) }

// ---- Lua / 内置解密 ----

// ListDecryptors 重新扫描脚本目录并返回每个脚本的状态
// （无效脚本携带 Err 字段，界面应显示为红色/禁用状态）。
func (a *App) ListDecryptors() []luadec.Script { return a.lua.List() }

// DecryptSessionBody 对指定会话的请求或响应体运行 Lua 解密脚本。
// which = "req" 表示请求体，"resp" 表示响应体。
func (a *App) DecryptSessionBody(name string, id int64, which string) ([]byte, error) {
	s, ok := a.store.Get(id)
	if !ok {
		return nil, errors.New("会话不存在")
	}
	ref := s.RespBody
	dir := "down"
	if which == "req" {
		ref, dir = s.ReqBody, "up"
	}
	if ref == nil {
		return nil, errors.New("无内容")
	}
	data, ok := a.store.BlobChunk(ref.Key, 0, ref.Size)
	if !ok {
		return nil, errors.New("读取内容失败")
	}
	return a.lua.Decrypt(name, luadec.Context{
		Protocol: string(s.Kind), Direction: dir, URL: s.URL, Host: s.Host, Data: data,
	})
}

// DecryptBytes 对任意字节数据（如 TCP/UDP/WebSocket 帧）运行 Lua 解密脚本。
func (a *App) DecryptBytes(name string, data []byte, protocol, direction, url, host string) ([]byte, error) {
	return a.lua.Decrypt(name, luadec.Context{
		Protocol: protocol, Direction: direction, URL: url, Host: host, Data: data,
	})
}

// ---- 会话数据（分页 / 分块）----

func (a *App) ListSessions(cursor int64, limit int, filter model.Filter) model.Page {
	return a.store.Page(cursor, limit, filter)
}

func (a *App) GetSession(id int64) *model.Session {
	s, _ := a.store.Get(id)
	return s
}

func (a *App) GetBody(key string, offset int64, length int64) []byte {
	b, _ := a.store.BlobChunk(key, offset, length)
	return b
}

func (a *App) GetSubMessages(sessionID int64, offset int, limit int) SubPageResult {
	items, total := a.store.SubPage(sessionID, offset, limit)
	return SubPageResult{Items: items, Total: total}
}

func (a *App) ClearSessions() { a.store.Clear() }
