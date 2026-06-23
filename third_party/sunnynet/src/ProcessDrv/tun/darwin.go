//go:build darwin
// +build darwin

package tun

import (
	"github.com/qtgolang/SunnyNet/src/processdrv/processcheck"
	"github.com/qtgolang/SunnyNet/src/processdrv/tun/tun"
)

var dev = tun.NewTun{}

func IsRun() bool {
	return dev.IsRunning
}

func Install() bool {
	return true
}

func SetHandle(Handle tun.TcpFunc, udpSendReceiveFunc tun.UdpFunc, sunny tun.Interface) bool {
	dev.ProxyPort = uint16(sunny.Port())
	dev.Sunny = sunny
	dev.CheckProcess = processcheck.CheckPidByName
	dev.SetHandle(Handle, udpSendReceiveFunc)
	return true
}
func Run() bool {
	if dev.IsRunning {
		return true
	}
	return dev.OnTunCreated(0)
}
func Close() bool {
	dev.IsRunning = false
	return true
}
func Name() string {
	return "utun"
}

func UnInstall() bool {
	return true
}
func SetFd(fd int) bool {
	return true
}
