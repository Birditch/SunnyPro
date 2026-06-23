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

	"github.com/qtgolang/SunnyNet/sunnynet"
	"sunnypro/internal/eventbus"
	"sunnypro/internal/store"
)

// Engine wraps a single SunnyNet capture instance and its lifecycle.
type Engine struct {
	mu           sync.Mutex
	sunny        *sunnynet.Sunny
	store        store.Store
	hub          *eventbus.Hub
	running      bool
	port         int
	proxyEnabled bool
}

// New builds an engine bound to a store and event hub.
func New(st store.Store, hub *eventbus.Hub) *Engine {
	return &Engine{store: st, hub: hub}
}

// Status is a snapshot for the toolbar/status bar.
type Status struct {
	Running      bool `json:"running"`
	Port         int  `json:"port"`
	ProxyEnabled bool `json:"proxyEnabled"`
}

// Status returns the current engine state.
func (e *Engine) Status() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	return Status{Running: e.running, Port: e.port, ProxyEnabled: e.proxyEnabled}
}

// Start creates the SunnyNet instance, wires callbacks, and begins listening.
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
	return nil
}

// Stop closes capture and, crucially, restores the system proxy if we set it —
// this is also the graceful path for the app's OnShutdown so a clean exit never
// leaves the OS proxy dangling. (Crash-time restore via watchdog is a later phase.)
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

// InstallCert generates/installs the local root CA (returns a status string).
// Compliance: this is an explicit, user-triggered action — never silent.
func (e *Engine) InstallCert() (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil {
		return "", errors.New("抓包未启动")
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
