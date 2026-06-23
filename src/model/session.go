// Package model defines the unified, frontend-facing data model shared by all
// captured protocols (HTTP/WS/TCP/UDP). The list view consumes lightweight
// Summary rows; large bodies are stored by reference (BlobRef) and fetched on
// demand so the frontend never receives full payloads. See
// docs/ARCHITECTURE_REVIEW.md §F.3.
package model

// Kind is the protocol family of a captured session.
type Kind string

const (
	KindHTTP Kind = "http"
	KindWS   Kind = "ws"
	KindTCP  Kind = "tcp"
	KindUDP  Kind = "udp"
)

// State is the lifecycle state of a session.
type State string

const (
	StateCapturing State = "capturing" // request in flight / connection open
	StateComplete  State = "complete"  // finished normally
	StateError     State = "error"     // failed
	StateBlocked   State = "blocked"   // stopped/mocked by a rule or breakpoint
	StateTunneled  State = "tunneled"  // passed through without decryption (MustTcp)
)

// BlobRef references a large body stored out-of-line. The frontend pulls the
// bytes via a chunked API; it never receives the body inline in a list.
type BlobRef struct {
	Key      string `json:"key"`
	Size     int64  `json:"size"`
	SHA256   string `json:"sha256,omitempty"`
	Encoding string `json:"encoding,omitempty"` // content-encoding as seen on the wire
}

// TLSInfo carries handshake/decryption diagnostics. Several fields are marked
// "needs build" in the architecture review (JA3/version/cipher surface) and are
// populated as that backend support lands. Decryptable+Diagnostic drive the
// compliant "why can't this be decrypted" UX (never a bypass).
type TLSInfo struct {
	SNI         string   `json:"sni,omitempty"`
	ALPN        string   `json:"alpn,omitempty"`
	Version     string   `json:"version,omitempty"`
	Cipher      string   `json:"cipher,omitempty"`
	JA3         string   `json:"ja3,omitempty"`
	JA3S        string   `json:"ja3s,omitempty"`
	Issuer      string   `json:"issuer,omitempty"`
	SAN         []string `json:"san,omitempty"`
	NotAfter    int64    `json:"notAfter,omitempty"`
	Decryptable bool     `json:"decryptable"`
	Diagnostic  string   `json:"diagnostic,omitempty"`
}

// Session is the full record for one captured exchange. Bodies are references.
type Session struct {
	ID          int64  `json:"id"`
	Kind        Kind   `json:"kind"`
	Time        int64  `json:"time"`       // start, unix milliseconds
	DurationMs  int64  `json:"durationMs"` // 0 while capturing
	PID         int    `json:"pid"`
	ProcessName string `json:"processName,omitempty"`
	ClientIP    string `json:"clientIp,omitempty"`
	LocalAddr   string `json:"localAddr,omitempty"`
	RemoteAddr  string `json:"remoteAddr,omitempty"`

	// HTTP / WS summary fields.
	Method   string `json:"method,omitempty"`
	URL      string `json:"url,omitempty"`
	Host     string `json:"host,omitempty"`
	Path     string `json:"path,omitempty"`
	Scheme   string `json:"scheme,omitempty"`
	Proto    string `json:"proto,omitempty"`
	Status   int    `json:"status,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	ReqSize  int64  `json:"reqSize"`
	RespSize int64  `json:"respSize"`

	// Detail-only (omitted from Summary): headers + body references.
	ReqHeaders  map[string][]string `json:"reqHeaders,omitempty"`
	RespHeaders map[string][]string `json:"respHeaders,omitempty"`
	ReqBody     *BlobRef            `json:"reqBody,omitempty"`
	RespBody    *BlobRef            `json:"respBody,omitempty"`

	TLS *TLSInfo `json:"tls,omitempty"`

	SubMsgCount int    `json:"subMsgCount,omitempty"`
	Note        string `json:"note,omitempty"`
	Color       string `json:"color,omitempty"`
	Error       string `json:"error,omitempty"`
	State       State  `json:"state"`
}

// Summary is the lightweight row sent to the virtualized list. No headers/bodies.
type Summary struct {
	ID          int64  `json:"id"`
	Kind        Kind   `json:"kind"`
	Time        int64  `json:"time"`
	DurationMs  int64  `json:"durationMs"`
	PID         int    `json:"pid"`
	ProcessName string `json:"processName,omitempty"`
	ClientIP    string `json:"clientIp,omitempty"`
	RemoteAddr  string `json:"remoteAddr,omitempty"`
	Method      string `json:"method,omitempty"`
	URL         string `json:"url,omitempty"`
	Host        string `json:"host,omitempty"`
	Path        string `json:"path,omitempty"`
	Scheme      string `json:"scheme,omitempty"`
	Proto       string `json:"proto,omitempty"`
	Status      int    `json:"status,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
	ReqSize     int64  `json:"reqSize"`
	RespSize    int64  `json:"respSize"`
	TLSState    string `json:"tlsState,omitempty"`
	SubMsgCount int    `json:"subMsgCount,omitempty"`
	Note        string `json:"note,omitempty"`
	Color       string `json:"color,omitempty"`
	Error       string `json:"error,omitempty"`
	State       State  `json:"state"`
	HasReqBody  bool   `json:"hasReqBody"`
	HasRespBody bool   `json:"hasRespBody"`
}

// ToSummary returns the lightweight row for list rendering.
func (s *Session) ToSummary() Summary {
	tlsState := ""
	if s.TLS != nil {
		if s.TLS.Version != "" {
			tlsState = s.TLS.Version
		} else if s.TLS.SNI != "" {
			tlsState = "TLS"
		}
		if !s.TLS.Decryptable && s.TLS.Diagnostic != "" {
			tlsState = "未解密"
		}
	}
	return Summary{
		ID: s.ID, Kind: s.Kind, Time: s.Time, DurationMs: s.DurationMs,
		PID: s.PID, ProcessName: s.ProcessName, ClientIP: s.ClientIP, RemoteAddr: s.RemoteAddr,
		Method: s.Method, URL: s.URL, Host: s.Host, Path: s.Path, Scheme: s.Scheme,
		Proto: s.Proto, Status: s.Status, MimeType: s.MimeType,
		ReqSize: s.ReqSize, RespSize: s.RespSize, TLSState: tlsState,
		SubMsgCount: s.SubMsgCount, Note: s.Note, Color: s.Color, Error: s.Error, State: s.State,
		HasReqBody: s.ReqBody != nil, HasRespBody: s.RespBody != nil,
	}
}

// SubMessage is a single frame of a streaming session (WS/TCP/UDP).
type SubMessage struct {
	SessionID int64    `json:"sessionId"`
	Seq       int      `json:"seq"`
	Time      int64    `json:"time"`
	Direction string   `json:"direction"` // "up" (client→server) | "down" (server→client)
	Opcode    int      `json:"opcode,omitempty"`
	Length    int      `json:"length"`
	Body      *BlobRef `json:"body,omitempty"`
	Preview   string   `json:"preview,omitempty"` // short UTF-8 preview, truncated
}

// Filter is the (subset, Phase 2) server-side filter applied during paging.
type Filter struct {
	Kinds        []Kind `json:"kinds,omitempty"`
	Method       string `json:"method,omitempty"`
	Host         string `json:"host,omitempty"`
	StatusMin    int    `json:"statusMin,omitempty"`
	StatusMax    int    `json:"statusMax,omitempty"`
	MimeContains string `json:"mimeContains,omitempty"`
	Process      string `json:"process,omitempty"`
	PID          int    `json:"pid,omitempty"`
	Text         string `json:"text,omitempty"` // matched against URL (case-insensitive)
}

// Page is a cursor-paginated slice of summaries. Cursor is an exclusive upper
// bound on ID (newest-first paging): pass NextCursor to fetch older rows.
type Page struct {
	Items      []Summary `json:"items"`
	Total      int       `json:"total"`      // total matching the filter
	NextCursor int64     `json:"nextCursor"` // pass to get the next (older) page
	HasMore    bool      `json:"hasMore"`
}
