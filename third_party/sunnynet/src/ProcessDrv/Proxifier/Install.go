//go:build windows
// +build windows

package proxifier

import (
	"github.com/qtgolang/SunnyNet/src/processdrv/info"
	"github.com/qtgolang/SunnyNet/src/resource"
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

func Run(name string, arg ...string) int {
	cmd := exec.Command(name, arg...)
	if runtime.GOOS == "windows" {
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	}
	_ = cmd.Run()
	return cmd.ProcessState.ExitCode()
}
func UnInstall() {
	if info.Is64Windows {
		var oldValue uintptr
		if !info.WindowsX64 {
			oldValue = info.Wow64DisableWow64FsRedirection()
		}
		unInstall64()
		unInstall32()
		if !info.WindowsX64 {
			info.Wow64RevertWow64FsRedirection(oldValue)
		}
	}
	Run("shutdown", "/r", "/f", "/t", "0")
	return
}

func unInstall64() {
	BasePath := info.WindowsDirectory + "System32\\"
	installFile := info.WindowsDirectory + "installPrxer64.exe"
	baseUnInstall(BasePath, installFile, false)
}
func baseUnInstall(BasePath, installFile string, x86 bool) {
	lsp := BasePath + "PrxerDrv.dll"
	nsp := BasePath + "PrxerNsp.dll"
	if x86 {
		info.WriteFile(installFile, resource.X32InstallLSP)
	} else {
		info.WriteFile(installFile, resource.X64InstallLSP)
	}
	resource.SetAdminRun(installFile)
	defer func() {
		os.Remove(installFile)
	}()
	Run(installFile, "un")
	//可能删除了不,可以有文件正在使用未卸载,那就移动到临时目录,等系统重启后，从临时目录删除
	_ = os.Remove(lsp)
	_ = os.Remove(nsp)
	_ = info.MoveFileToTempDir(lsp, "Sunny_Prxer_"+info.RandomLetters(32)+extensionsTemp)
	_ = info.MoveFileToTempDir(nsp, "Sunny_Prxer_"+info.RandomLetters(32)+extensionsTemp)
}

var extensionsTemp = ".tmpSys"

func unInstall32() {
	BasePath := info.WindowsDirectory + "SysWOW64\\"
	/*
		//32位系统无法使用,不知道什么原因
		if !info.Is64Windows {
			BasePath = info.WindowsDirectory + "System32\\"
		}
	*/
	installFile := info.WindowsDirectory + "installPrxer32.exe"
	baseUnInstall(BasePath, installFile, true)
}

func Install() bool {
	if info.Is64Windows {
		var oldValue uintptr
		if !info.WindowsX64 {
			oldValue = info.Wow64DisableWow64FsRedirection()
		}
		a, b := Install64()
		c, d := Install32()
		if !info.WindowsX64 {
			info.Wow64RevertWow64FsRedirection(oldValue)
		}
		return a == true && b == true && c == true && d == true
	}
	//32位系统无法使用,不知道什么原因
	return false

	/*
		a, b := Install32()
		return a == true && b == true
	*/
}
func Install64() (bool, bool) {
	BasePath := info.WindowsDirectory + "System32\\"
	installFile := info.WindowsDirectory + "installPrxer64.exe"
	return baseInstall(BasePath, installFile, false)
}
func Install32() (bool, bool) {
	BasePath := info.WindowsDirectory + "SysWOW64\\"
	/*
		//32位系统无法使用,不知道什么原因
		if !info.Is64Windows {
			BasePath = info.WindowsDirectory + "System32\\"
		}
	*/
	installFile := info.WindowsDirectory + "installPrxer32.exe"
	return baseInstall(BasePath, installFile, true)
}
func baseInstall(BasePath, installFile string, x86 bool) (bool, bool) {
	lsp := BasePath + "PrxerDrv.dll"
	nsp := BasePath + "PrxerNsp.dll"
	if x86 {
		info.WriteFile(installFile, resource.X32InstallLSP)
	} else {
		info.WriteFile(installFile, resource.X64InstallLSP)
	}
	resource.SetAdminRun(installFile)
	defer func() {
		os.Remove(installFile)
	}()
	a := installLsp(installFile, lsp, x86)
	b := installNsp(installFile, nsp, x86)
	return a, b
}
func installLsp(installFile, lsp string, x86 bool) bool {
	if Run(installFile, "il") == 1 {
		return true
	}
	if x86 {
		info.WriteFile(lsp, resource.X32PrxerDrv)
	} else {
		info.WriteFile(lsp, resource.X64PrxerDrv)
	}
	Run(installFile, "l")
	return Run(installFile, "il") == 1
}
func installNsp(installFile, nsp string, x86 bool) bool {
	if Run(installFile, "in") == 1 {
		return true
	}
	if x86 {
		info.WriteFile(nsp, resource.X32PrxerNsp)
	} else {
		info.WriteFile(nsp, resource.X64PrxerNsp)
	}
	Run(installFile, "n")
	return Run(installFile, "in") == 1
}
