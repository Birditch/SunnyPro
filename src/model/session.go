// Package model 定义了所有捕获协议（HTTP/WS/TCP/UDP）共用的统一前端数据模型。
// 列表视图消费轻量级 Summary 行；大型 Body 通过引用（BlobRef）存储，按需获取，
// 前端不会在列表中直接接收完整载荷。详见
// docs/ARCHITECTURE_REVIEW.md §F.3。
package model

// Kind 是捕获会话的协议族。
type Kind string

const (
	KindHTTP Kind = "http"
	KindWS   Kind = "ws"
	KindTCP  Kind = "tcp"
	KindUDP  Kind = "udp"
)

// State 是会话的生命周期状态。
type State string

const (
	StateCapturing State = "capturing" // 请求进行中 / 连接已打开
	StateComplete  State = "complete"  // 正常完成
	StateError     State = "error"     // 失败
	StateBlocked   State = "blocked"   // 被规则或断点拦截/模拟
	StateTunneled  State = "tunneled"  // 未解密直接透传（MustTcp）
)

// BlobRef 引用一个存储在行外的大型 Body。前端通过分块 API 拉取字节，
// 列表中不会直接内联接收 Body 内容。
type BlobRef struct {
	Key      string `json:"key"`
	Size     int64  `json:"size"`
	SHA256   string `json:"sha256,omitempty"`
	Encoding string `json:"encoding,omitempty"` // 传输层实际看到的 content-encoding
}

// TLSInfo 携带握手/解密诊断信息。架构评审中若干字段标记为"待实现"
//（JA3/版本/加密套件等），随后端支持落地后填充。
// Decryptable+Diagnostic 驱动"为何无法解密"的合规提示 UI（不作为绕过手段）。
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

// Session 是单次捕获交换的完整记录，Body 以引用形式存储。
type Session struct {
	ID          int64  `json:"id"`
	Kind        Kind   `json:"kind"`
	Time        int64  `json:"time"`       // 开始时间，Unix 毫秒
	DurationMs  int64  `json:"durationMs"` // 捕获中为 0
	PID         int    `json:"pid"`
	ProcessName string `json:"processName,omitempty"`
	ClientIP    string `json:"clientIp,omitempty"`
	LocalAddr   string `json:"localAddr,omitempty"`
	RemoteAddr  string `json:"remoteAddr,omitempty"`

	// HTTP / WS 摘要字段。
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

	// 仅详情使用（Summary 中省略）：请求头/响应头及 Body 引用。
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

// Summary 是发送给虚拟化列表的轻量级行数据，不含请求头/响应头及 Body。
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

// ToSummary 返回用于列表渲染的轻量级行数据。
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

// SubMessage 是流式会话（WS/TCP/UDP）的单个帧。
type SubMessage struct {
	SessionID int64    `json:"sessionId"`
	Seq       int      `json:"seq"`
	Time      int64    `json:"time"`
	Direction string   `json:"direction"` // "up"（客户端→服务端）| "down"（服务端→客户端）
	Opcode    int      `json:"opcode,omitempty"`
	Length    int      `json:"length"`
	Body      *BlobRef `json:"body,omitempty"`
	Preview   string   `json:"preview,omitempty"` // 短 UTF-8 预览，已截断
}

// Filter 是分页查询时应用的服务端过滤条件（子集，Phase 2）。
type Filter struct {
	Kinds        []Kind `json:"kinds,omitempty"`
	Method       string `json:"method,omitempty"`
	Host         string `json:"host,omitempty"`
	StatusMin    int    `json:"statusMin,omitempty"`
	StatusMax    int    `json:"statusMax,omitempty"`
	MimeContains string `json:"mimeContains,omitempty"`
	Process      string `json:"process,omitempty"`
	PID          int    `json:"pid,omitempty"`
	Text         string `json:"text,omitempty"` // 匹配 URL（大小写不敏感）
}

// Page 是摘要的游标分页切片。游标为 ID 的独占上界（最新优先分页）：
// 传入 NextCursor 可获取更旧的行。
type Page struct {
	Items      []Summary `json:"items"`
	Total      int       `json:"total"`      // 符合过滤条件的总数
	NextCursor int64     `json:"nextCursor"` // 传入此值可获取下一页（更旧的行）
	HasMore    bool      `json:"hasMore"`
}
