// Package engine 将 SunnyNet 抓包引擎适配到 SunnyPro 的数据层。
// 它持有 *sunnynet.Sunny 实例，注册四个强类型的 Go 回调，
// 并将每个事件转换为统一的 model.Session，把权威数据写入 store，
// 把轻量级通知推送到 hub。
//
// SunnyNet 通过 go.mod replace => ../ 直接导入，而非通过 C-ABI DLL ——
// 详见 docs/ARCHITECTURE_REVIEW.md §F.1。因此需要 CGO；
// 请使用 build-toolchain memory 中记录的工具链进行构建。
package engine

import (
	"errors"
	"sync"
	"sync/atomic"

	"SunnyPro/src/eventbus"
	"SunnyPro/src/store"
	"SunnyPro/src/sunnynet"
)

// Options 对应"通用"设置项。这些选项保存在引擎上，并在 Start 时以及每次变更时
// （重新）应用到运行中的 SunnyNet 实例。
type Options struct {
	RandomTLS      bool   `json:"randomTLS"`
	DisableTCP     bool   `json:"disableTCP"`
	DisableUDP     bool   `json:"disableUDP"`
	NoBrowserCache bool   `json:"noBrowserCache"`
	AuthMode       bool   `json:"authMode"`
	AuthUser       string `json:"authUser"`
	AuthPass       string `json:"authPass"`
}

// Engine 封装单个 SunnyNet 抓包实例及其生命周期。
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
	noCache      atomic.Bool // 热路径标志，由 HTTP 回调读取
}

// New 构建一个绑定到 store 和事件 hub 的引擎。默认驱动 = NFAPI。
func New(st store.Store, hub *eventbus.Hub) *Engine {
	return &Engine{store: st, hub: hub, driverMode: 1, procNames: map[string]bool{}}
}

// Status 是工具栏/状态栏/设置的快照。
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

// Status 返回当前引擎状态。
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

// Start 创建 SunnyNet 实例，连接回调，并应用选项/驱动配置。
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

// Stop 关闭抓包，并在之前由我们设置系统代理的情况下恢复原状。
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

// SetSystemProxy 切换 Windows 系统代理，使其指向我们的监听端口。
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

// ---- 通用选项 ----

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

// ApplyOptions 保存并应用通用设置。
func (e *Engine) ApplyOptions(o Options) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.opts = o
	e.applyOptionsLocked()
}

// noBrowserCacheEnabled 由 HTTP 回调读取（无锁）。
func (e *Engine) noBrowserCacheEnabled() bool { return e.noCache.Load() }

// ---- 证书 ----

// InstallCert 生成并安装本地根 CA（显式，由用户触发）。
func (e *Engine) InstallCert() (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil {
		return "", errors.New("请先启动抓包")
	}
	return e.sunny.InstallCert(), nil
}

// ExportCert 返回根 CA 证书字节（PEM 格式），供手动安装使用。
func (e *Engine) ExportCert() []byte {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny == nil {
		return nil
	}
	return e.sunny.ExportCert()
}

// LoadRootP12 加载自定义 P12/PFX 并将其用作根 CA，返回 CN。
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

// ---- 进程拦截 / 驱动 ----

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

// OpenDriver 加载抓包驱动（0=Proxifier 1=NFAPI 2=Tun）。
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

// CloseDriver 卸载抓包驱动。
func (e *Engine) CloseDriver() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.sunny != nil && e.driverOn {
		e.sunny.UnDrive()
	}
	e.driverOn = false
}

// ProcessAddName 将进程名（如 chrome.exe）添加到抓包过滤器。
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

// ProcessDelName 从抓包过滤器中移除一个进程名。
func (e *Engine) ProcessDelName(name string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.procNames, name)
	if e.sunny != nil && e.driverOn {
		e.sunny.ProcessDelName(name)
	}
}

// SetCaptureAll 切换是否抓取所有进程（会覆盖按进程名的过滤设置）。
func (e *Engine) SetCaptureAll(on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.captureAll = on
	if e.sunny != nil && e.driverOn {
		e.sunny.ProcessALLName(on, false)
	}
}
