//go:build android
// +build android

package tun

import (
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
	dev.SetHandle(Handle, udpSendReceiveFunc)
	return true
}
func Run() bool {
	dev.IsRunning = true
	return true
}
func Close() bool {
	dev.IsRunning = false
	return true
}
func Name() string {
	return "tun"
}

func UnInstall() bool {
	return true
}
func SetFd(fd int) bool {
	go dev.OnTunCreated(fd)
	return true
}
