// Package engine adapts the SunnyNet capture engine to SunnyPro's data plane.
// It owns the *sunnynet.Sunny instance, registers the four strongly-typed Go
// callbacks, and translates each event into the unified model.Session, pushing
// authoritative data into the store and lightweight notifications into the hub.
//
// SunnyNet is imported directly (go.mod replace => ../) rather than via the
// C-ABI DLL — see docs/ARCHITECTURE_REVIEW.md §F.1. CGO is therefore required;
// build with the toolchain documented in the build-toolchain memory.
package engine

import (
	"errors"
	"sync"
	"sync/atomic"

	"SunnyPro/src/eventbus"
	"SunnyPro/src/store"
	"SunnyPro/src/sunnynet"
)

// Options mirrors the "General" settings. They are stored on the engine and
// (re)applied to the live SunnyNet instance on Start and whenever changed.
type Options struct {
	RandomTLS      bool   `json:"randomTLS"`
	DisableTCP     bool   `json:"disableTCP"`
	DisableUDP     bool   `json:"disableUDP"`
	NoBrowserCache bool   `json:"noBrowserCache"`
	AuthMode       bool   `json:"authMode"`
	AuthUser       string `json:"authUser"`
	AuthPass       string `json:"authPass"`
}

// Engine wraps a single SunnyNet capture instance and its lifecycle.
type Engine struct {
	mu           sync.Mutex
	sunny        *sunnynet.Sunny
	store        store.Store
	hub          *eventbus.Hub
	running      bool
	port         int
	proxyEnabled bool
	opts         Options
	driverOn     bool
	driverMode   int // 0=Proxifier 1=NFAPI 2=Tun
	captureAll   bool
	procNames    map[string]bool
	noCache      atomic.Bool // hot-path flag read by the HTTP callback
}

// New builds an engine bound to a store and event hub. Default driver = NFAPI.
func New(st store.Store, hub *eventbus.Hub) *Engine {
	return &Engine{store: st, hub: hub, driverMode: 1, procNames: map[string]bool{}}
}

// Status is a snapshot for the toolbar/status bar/settings.
type Status struct {
	Running      bool     `json:"running"`
	Port         int      `json:"port"`
	ProxyEnabled bool     `json:"proxyEnabled"`
	Options      Options  `json:"options"`
	DriverOn     bool     `json:"driverOn"`
	DriverMode   int      `json:"driverMode"`
	CaptureAll   bool     `json:"captureAll"`
	ProcessNames []string `json:"processNames"`
}

// Status returns the current engine state.
func (e *Engine) Status() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	names := make([]string, 0, len(e.procNames))
	for n := range e.procNames {
		names = append(names, n)
	}
	return Status{
		Running: e.running, Port: e.port, ProxyEnabled: e.proxyEnabled,
		Options: e.opts, DriverOn: e.driverOn, DriverMode: e.driverMode,
		CaptureAll: e.captureAll, ProcessNames: names,
	}
}

// Start creates the SunnyNet instance, wires callbacks, applies options/driver.
func (e *Engine) Start(port int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.running {
		return nil
	}
	if port <= 0 || port > 65535 {
		return errors.New("端口号无效")
	}
	s := sunnynet.NewSunny()
	s.SetPort(port)
	s.SetGoCallback(e.httpCallback, e.tcpCallback, e.wsCallback, e.udpCallback)
	s.Start()
	if s.Error != nil {
		return s.Error
	}
	e.sunny = s
	e.running = true
	e.port = port
	e.applyOptionsLocked()
	if e.driverOn {
		e.applyDriverLocked()
	}
	return nil
}

// Stop closes capture and restores the system proxy if we set it.
func (e *Engine) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return nil
	}
	if e.sunny != nil {
		if e.proxyEnabled {
			e.sunny.CancelIEProxy()
			e.proxyEnabled = false
		}
		if e.driverOn {
			e.sunny.UnDrive()
		}
		e.sunny.Close()
	}
	e.running = false
	e.sunny = nil
	return nil
}

// SetSystemProxy toggles the Windows system proxy to point at our listener.
func (e *Engine) SetSystemProxy(on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil || !e.running {
		return errors.New("抓包未启动")
	}
	if on {
		if !e.sunny.SetIEProxy() {
			return errors.New("设置系统代理失败(可能需要管理员权限)")
		}
		e.proxyEnabled = true
	} else {
		e.sunny.CancelIEProxy()
		e.proxyEnabled = false
	}
	return nil
}

// ---- General options ----

func (e *Engine) applyOptionsLocked() {
	e.noCache.Store(e.opts.NoBrowserCache)
	if e.sunny == nil {
		return
	}
	e.sunny.SetRandomTLS(e.opts.RandomTLS)
	e.sunny.DisableTCP(e.opts.DisableTCP)
	e.sunny.DisableUDP(e.opts.DisableUDP)
	if e.opts.AuthMode {
		if e.opts.AuthUser != "" {
			e.sunny.Socket5AddUser(e.opts.AuthUser, e.opts.AuthPass)
		}
		e.sunny.Socket5VerifyUser(true)
	} else {
		e.sunny.Socket5VerifyUser(false)
	}
}

// ApplyOptions stores and applies the General settings.
func (e *Engine) ApplyOptions(o Options) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.opts = o
	e.applyOptionsLocked()
}

// noBrowserCacheEnabled is read by the HTTP callback (lock-free).
func (e *Engine) noBrowserCacheEnabled() bool { return e.noCache.Load() }

// ---- Certificates ----

// InstallCert generates/installs the local root CA (explicit, user-triggered).
func (e *Engine) InstallCert() (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil {
		return "", errors.New("请先启动抓包")
	}
	return e.sunny.InstallCert(), nil
}

// ExportCert returns the root CA certificate bytes (PEM) for manual install.
func (e *Engine) ExportCert() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil {
		return nil
	}
	return e.sunny.ExportCert()
}

// LoadRootP12 loads a custom P12/PFX and uses it as the root CA. Returns the CN.
func (e *Engine) LoadRootP12(path, password string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil {
		return "", errors.New("请先启动抓包")
	}
	cm := sunnynet.NewCertManager()
	if !cm.LoadP12Certificate(path, password) {
		return "", errors.New("载入 P12 证书失败(文件或密码错误)")
	}
	e.sunny.SetCert(cm.Context())
	if e.sunny.Error != nil {
		return "", e.sunny.Error
	}
	return cm.GetCommonName(), nil
}

// ---- Process interception / drivers ----

func (e *Engine) applyDriverLocked() {
	if e.sunny == nil {
		return
	}
	for n := range e.procNames {
		e.sunny.ProcessAddName(n)
	}
	if e.captureAll {
		e.sunny.ProcessALLName(true, false)
	}
}

// OpenDriver loads a capture driver (0=Proxifier 1=NFAPI 2=Tun).
func (e *Engine) OpenDriver(mode int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil || !e.running {
		return errors.New("请先启动抓包")
	}
	if mode < 0 || mode > 2 {
		return errors.New("无效的驱动模式")
	}
	if !e.sunny.OpenDrive(mode) {
		return errors.New("驱动启动失败(通常需要管理员权限)")
	}
	e.driverOn = true
	e.driverMode = mode
	e.applyDriverLocked()
	return nil
}

// CloseDriver unloads the capture driver.
func (e *Engine) CloseDriver() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny != nil && e.driverOn {
		e.sunny.UnDrive()
	}
	e.driverOn = false
}

// ProcessAddName adds a process name (e.g. chrome.exe) to the capture filter.
func (e *Engine) ProcessAddName(name string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if name == "" {
		return
	}
	e.procNames[name] = true
	if e.sunny != nil && e.driverOn {
		e.sunny.ProcessAddName(name)
	}
}

// ProcessDelName removes a process name from the capture filter.
func (e *Engine) ProcessDelName(name string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.procNames, name)
	if e.sunny != nil && e.driverOn {
		e.sunny.ProcessDelName(name)
	}
}

// SetCaptureAll toggles capturing all processes (overrides per-name filter).
func (e *Engine) SetCaptureAll(on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.captureAll = on
	if e.sunny != nil && e.driverOn {
		e.sunny.ProcessALLName(on, false)
	}
}
