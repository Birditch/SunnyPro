//go:build !windows
// +build !windows

package resource

func SetAdminRun(path string) error {
	return nil
}

var WinDivert64 []byte
 
var WinDivert32 []byte
