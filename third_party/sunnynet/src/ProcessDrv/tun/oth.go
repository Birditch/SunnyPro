//go:build !android && !darwin && !linux && !windows
// +build !android,!darwin,!linux,!windows

package tun

import (
	"github.com/qtgolang/SunnyNet/src/processdrv/tun/tun"
)

func IsRun() bool {
	return false
}

func Install() bool {
	return false
}

func SetHandle(Handle tun.TcpFunc, udpSendReceiveFunc tun.UdpFunc, sunny tun.Interface) bool {
	return true
}
func Run() bool {
	return false
}
func Close() bool {
	return true
}
func Name() string {
	return "null"
}

func UnInstall() bool {
	return true
}
func SetFd(fd int) bool {
	return true
}
