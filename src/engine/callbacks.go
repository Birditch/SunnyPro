package engine

import (
	"encoding/hex"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"SunnyPro/src/sunnynet"
	snhttp "SunnyPro/src/http"
	"SunnyPro/src/public"
	"SunnyPro/src/model"
)

func nowMs() int64 { return time.Now().UnixMilli() }

// convHeader copies SunnyNet's (vendored) http.Header into a plain map.
func convHeader(h snhttp.Header) map[string][]string {
	if len(h) == 0 {
		return nil
	}
	out := make(map[string][]string, len(h))
	for k, v := range h {
		cp := make([]string, len(v))
		copy(cp, v)
		out[k] = cp
	}
	return out
}

func headerFirst(h map[string][]string, key string) string {
	for k, v := range h {
		if strings.EqualFold(k, key) && len(v) > 0 {
			return v[0]
		}
	}
	return ""
}

func mimeOf(h map[string][]string) string {
	ct := headerFirst(h, "Content-Type")
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	return strings.TrimSpace(ct)
}

func fillURLParts(s *model.Session) {
	if s.URL == "" {
		return
	}
	u, err := url.Parse(s.URL)
	if err != nil || u == nil {
		return
	}
	s.Scheme = u.Scheme
	s.Host = u.Host
	p := u.Path
	if p == "" {
		p = "/"
	}
	s.Path = p
}

// preview returns a short, display-safe snippet of a frame for the stream view.
func preview(b []byte) string {
	const max = 256
	if len(b) == 0 {
		return ""
	}
	d := b
	if len(d) > max {
		d = d[:max]
	}
	if utf8.Valid(d) {
		return string(d)
	}
	return hex.EncodeToString(d)
}

// httpCallback handles HTTP/HTTPS request/response/fail events.
func (e *Engine) httpCallback(conn sunnynet.ConnHTTP) {
	id := int64(conn.Theology())
	switch conn.Type() {
	case public.HttpSendRequest:
		s := &model.Session{
			ID: id, Kind: model.KindHTTP, Time: nowMs(), State: model.StateCapturing,
			PID: conn.PID(), ProcessName: conn.GetProcessName(), ClientIP: conn.ClientIP(),
			LocalAddr: conn.LocalAddress(), Method: conn.Method(), URL: conn.URL(), Proto: conn.Proto(),
		}
		fillURLParts(s)
		s.ReqHeaders = convHeader(conn.GetRequestHeader())
		if b := conn.GetRequestBody(); len(b) > 0 {
			s.ReqBody = e.store.PutBlob(b, headerFirst(s.ReqHeaders, "Content-Encoding"))
			s.ReqSize = int64(len(b))
		}
		if s.Scheme == "https" {
			// SNI is the connect host; full handshake fields (version/cipher/JA3)
			// are "needs build" surface (see architecture review §B).
			s.TLS = &model.TLSInfo{SNI: s.Host, Decryptable: true}
		}
		e.store.Upsert(s)
		e.hub.Publish(s.ToSummary())

	case public.HttpResponseOK:
		s, ok := e.store.Get(id)
		if !ok {
			s = &model.Session{ID: id, Kind: model.KindHTTP, Time: nowMs(), URL: conn.URL(), Method: conn.Method()}
			fillURLParts(s)
		}
		s.Status = conn.GetResponseCode()
		if p := conn.GetResponseProto(); p != "" {
			s.Proto = p
		}
		if e.noBrowserCacheEnabled() {
			rh := conn.GetResponseHeader()
			rh.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
			rh.Set("Pragma", "no-cache")
			rh.Del("Etag")
			rh.Del("Last-Modified")
			rh.Del("Expires")
		}
		s.RespHeaders = convHeader(conn.GetResponseHeader())
		if b := conn.GetResponseBody(); len(b) > 0 {
			s.RespBody = e.store.PutBlob(b, headerFirst(s.RespHeaders, "Content-Encoding"))
			s.RespSize = int64(len(b))
		}
		s.MimeType = mimeOf(s.RespHeaders)
		if addr := conn.ServerAddress(); addr != "" {
			s.RemoteAddr = addr
		}
		if s.Time > 0 {
			s.DurationMs = nowMs() - s.Time
		}
		s.State = model.StateComplete
		e.store.Upsert(s)
		e.hub.Publish(s.ToSummary())

	case public.HttpRequestFail:
		s, ok := e.store.Get(id)
		if !ok {
			s = &model.Session{ID: id, Kind: model.KindHTTP, Time: nowMs(), URL: conn.URL(), Method: conn.Method()}
			fillURLParts(s)
		}
		s.Error = conn.Error()
		s.State = model.StateError
		if s.Time > 0 {
			s.DurationMs = nowMs() - s.Time
		}
		e.store.Upsert(s)
		e.hub.Publish(s.ToSummary())
	}
}

// wsCallback handles WebSocket lifecycle and per-frame events.
func (e *Engine) wsCallback(conn sunnynet.ConnWebSocket) {
	id := int64(conn.Theology())
	switch conn.Type() {
	case public.WebsocketConnectionOK:
		s := &model.Session{
			ID: id, Kind: model.KindWS, Time: nowMs(), State: model.StateCapturing,
			PID: conn.PID(), ProcessName: conn.GetProcessName(), ClientIP: conn.ClientIP(),
			LocalAddr: conn.LocalAddress(), URL: conn.URL(), Method: conn.Method(),
		}
		fillURLParts(s)
		e.store.Upsert(s)
		e.hub.Publish(s.ToSummary())

	case public.WebsocketUserSend, public.WebsocketServerSend:
		dir := "up"
		if conn.Type() == public.WebsocketServerSend {
			dir = "down"
		}
		body := conn.Body()
		e.store.AppendSub(model.SubMessage{
			SessionID: id, Time: nowMs(), Direction: dir, Opcode: conn.MessageType(),
			Length: len(body), Body: e.store.PutBlob(body, ""), Preview: preview(body),
		})
		if s, ok := e.store.Get(id); ok {
			e.hub.Publish(s.ToSummary())
		}

	case public.WebsocketDisconnect:
		if s, ok := e.store.Get(id); ok {
			s.State = model.StateComplete
			if s.Time > 0 {
				s.DurationMs = nowMs() - s.Time
			}
			e.store.Upsert(s)
			e.hub.Publish(s.ToSummary())
		}
	}
}

// tcpCallback handles raw TCP / TLS-TCP connections and their data frames.
func (e *Engine) tcpCallback(conn sunnynet.ConnTCP) {
	id := int64(conn.Theology())
	switch conn.Type() {
	case public.SunnyNetMsgTypeTCPAboutToConnect:
		s := &model.Session{
			ID: id, Kind: model.KindTCP, Time: nowMs(), State: model.StateCapturing,
			PID: conn.PID(), ProcessName: conn.GetProcessName(),
			LocalAddr: conn.LocalAddress(), RemoteAddr: conn.RemoteAddress(),
		}
		// At the about-to-connect phase, Body() holds the target address.
		if t := strings.TrimSpace(string(conn.Body())); t != "" {
			s.RemoteAddr = t
		}
		s.URL = "tcp://" + s.RemoteAddr
		fillURLParts(s)
		e.store.Upsert(s)
		e.hub.Publish(s.ToSummary())

	case public.SunnyNetMsgTypeTCPClientSend, public.SunnyNetMsgTypeTCPClientReceive:
		dir := "up"
		if conn.Type() == public.SunnyNetMsgTypeTCPClientReceive {
			dir = "down"
		}
		body := conn.Body()
		e.store.AppendSub(model.SubMessage{
			SessionID: id, Time: nowMs(), Direction: dir,
			Length: len(body), Body: e.store.PutBlob(body, ""), Preview: preview(body),
		})
		if s, ok := e.store.Get(id); ok {
			e.hub.Publish(s.ToSummary())
		}

	case public.SunnyNetMsgTypeTCPClose:
		if s, ok := e.store.Get(id); ok {
			s.State = model.StateComplete
			if s.Time > 0 {
				s.DurationMs = nowMs() - s.Time
			}
			e.store.Upsert(s)
			e.hub.Publish(s.ToSummary())
		}
	}
}

// udpCallback handles UDP datagrams (including DNS-over-UDP).
func (e *Engine) udpCallback(conn sunnynet.ConnUDP) {
	id := int64(conn.Theology())
	switch conn.Type() {
	case public.SunnyNetUDPTypeSend, public.SunnyNetUDPTypeReceive:
		s, ok := e.store.Get(id)
		if !ok {
			s = &model.Session{
				ID: id, Kind: model.KindUDP, Time: nowMs(), State: model.StateCapturing,
				PID: conn.PID(), ProcessName: conn.GetProcessName(),
				LocalAddr: conn.LocalAddress(), RemoteAddr: conn.RemoteAddress(),
			}
			s.URL = "udp://" + conn.RemoteAddress()
			fillURLParts(s)
			e.store.Upsert(s)
		}
		dir := "up"
		if conn.Type() == public.SunnyNetUDPTypeReceive {
			dir = "down"
		}
		body := conn.Body()
		e.store.AppendSub(model.SubMessage{
			SessionID: id, Time: nowMs(), Direction: dir,
			Length: len(body), Body: e.store.PutBlob(body, ""), Preview: preview(body),
		})
		if s, ok := e.store.Get(id); ok {
			e.hub.Publish(s.ToSummary())
		}

	case public.SunnyNetUDPTypeClosed:
		if s, ok := e.store.Get(id); ok {
			s.State = model.StateComplete
			if s.Time > 0 {
				s.DurationMs = nowMs() - s.Time
			}
			e.store.Upsert(s)
			e.hub.Publish(s.ToSummary())
		}
	}
}
