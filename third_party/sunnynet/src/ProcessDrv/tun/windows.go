//go:build windows
// +build windows

package tun

import (
	"bufio"
	"bytes"
	"io"
	"os/exec"
	"strings"
	"syscall"

	"github.com/qtgolang/SunnyNet/src/processdrv/info"
	"github.com/qtgolang/SunnyNet/src/processdrv/processcheck"
	"github.com/qtgolang/SunnyNet/src/processdrv/tun/tun"
	divert "github.com/qtgolang/SunnyNet/src/processdrv/tun/windivert"
	"github.com/qtgolang/SunnyNet/src/resource"
)

var Divert = divert.NewWinDivert()

func IsRun() bool {
	return Divert.IsRunning()
}

func Install() bool {
	if checkWinDivert() {
		return true
	}
	var oldValue uintptr
	if info.Is64Windows {
		//如果是32位进程 禁止文件重定向 驱动只能写到 system32 目录
		if !info.WindowsX64 {
			oldValue = info.Wow64DisableWow64FsRedirection()
		}
	}
	if info.Is64Windows {
		info.WriteFile(driver64File, resource.WinDivert64)
		registerWinDivert(driver64File)
	} else {
		info.WriteFile(driver32File, resource.WinDivert32)
		registerWinDivert(driver32File)
	}
	if info.Is64Windows {
		//如果是32位进程 恢复文件重定向
		if !info.WindowsX64 {
			info.Wow64RevertWow64FsRedirection(oldValue)
		}
	}
	return checkWinDivert()
}

func SetHandle(Handle tun.TcpFunc, udpSendReceiveFunc tun.UdpFunc, sunny tun.Interface) bool {
	Divert.SetHandle(Handle, processcheck.CheckPidByName, udpSendReceiveFunc)
	return true
}
func Run() bool {
	return Divert.Run()
}
func Close() bool {
	Divert.Close()
	return true
}
func Name() string {
	return "winDivert"
}

func UnInstall() bool {
	runCmd("sc", "stop", "WinDivert")
	runCmd("sc", "delete", "WinDivert")
	s := "Sunny_" + info.RandomLetters(32) + extensionsTemp
	_ = info.MoveFileToTempDir(driver32File, s)
	s = "Sunny_" + info.RandomLetters(32) + extensionsTemp
	_ = info.MoveFileToTempDir(driver64File, s)
	return true
}

// 安卓接口
func AndroidTunCreated(fd int) {}

var base = info.GetSystemDirectory() + "\\drivers\\"
var driver64File = base + "WinDivert64.sys"
var driver32File = base + "WinDivert32.sys"
var extensionsTemp = ".tmpSys"

func registerWinDivert(path string) {
	runCmd("sc", "create", "WinDivert", "type=kernel", "start=demand", `binPath=`+path)
}

// checkServer 安装证书 将证书安装到Windows系统内
func checkWinDivert() bool {
	return strings.Contains(strings.ReplaceAll(runCmd("sc", "query", "WinDivert"), " ", ""), "SERVICE_NAME:WinDivert")
}

func runCmd(Command string, args ...string) (res string) {
	cmd := exec.Command(Command, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err.Error()
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Start()
	var Buff bytes.Buffer
	reader := bufio.NewReader(stdout)
	for {
		line, err2 := reader.ReadBytes('\n')
		if err2 != nil || io.EOF == err2 {
			break
		}
		Buff.Write(line)
	}
	return Buff.String()
}

func SetFd(fd int) bool {
	return true
}
