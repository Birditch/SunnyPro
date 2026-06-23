//go:build !android
// +build !android

package javajni

import "net"

func LogError(msg string) {
}
func GetWifiAddr() []net.IP {

	return nil
}
