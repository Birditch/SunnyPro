//go:build !windows
// +build !windows

package processcheck

var ClosePidTCP = func(PID int) {
}
var CloseNameTCP = func(processName string) {
}
