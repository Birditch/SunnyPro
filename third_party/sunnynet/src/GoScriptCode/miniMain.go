//go:build mini
// +build mini

package goscriptcode

import (
	"github.com/qtgolang/SunnyNet/src/iface"
)

type GoScriptTypeHTTP func(iface.ConnHTTPScriptCall)
type GoScriptTypeWS func(iface.ConnWebSocketScriptCall)
type GoScriptTypeTCP func(iface.ConnTCPScriptCall)
type GoScriptTypeUDP func(iface.ConnUDPScriptCall)

type LogFuncInterface func(SunnyNetContext int, info ...any)
type SaveFuncInterface func(SunnyNetContext int, code []byte)

func RunCode(SunnyNetContext int, UserScriptCode []byte, log LogFuncInterface) (resError string, h GoScriptTypeHTTP, w GoScriptTypeWS, t GoScriptTypeTCP, u GoScriptTypeUDP) {
	return "DLL不支持脚本代码", nil, nil, nil, nil
}
