//go:build !go1.8
// +build !go1.8

package websocket

import (
	"SunnyPro/src/crypto/tls"
	"SunnyPro/src/http/httptrace"
)

func doHandshakeWithTrace(trace *httptrace.ClientTrace, tlsConn *tls.Conn, cfg *tls.Config) error {
	return doHandshake(tlsConn, cfg)
}
