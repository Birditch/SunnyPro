# SunnyPro Debugger 仓库审计与最终技术方案 (ARCHITECTURE_REVIEW)

> 文档目标：在对 `qtgolang/SunnyNet`（路径 `D:\SunnyNet`）进行真实代码审计的基础上，给出 **SunnyPro Debugger** 的最终技术方案。
> 约束：后端能力 100% 复用 SunnyNet/SunnyNetTools；前端仅做展示与交互；目标在 UI、性能、自动化、解密 UX、规则系统、开发者体验上超越 Fiddler / Charles / mitmproxy / Proxyman / HTTP Toolkit。
> 法律边界：仅用于用户自有设备/应用、企业授权测试、API 调试、自动化测试、安全研究；**不实现**静默抓包、授权绕过、第三方证书固定（cert-pinning）绕过、凭据窃取、隐藏 CA 安装、规避系统安全提示。
>
> 所有“已具备”能力均引用审计语料中的 `文件:行`；审计中确认缺失的，统一标注 **需新建 (build new)**。

---

## A. 摘要与结论

**一句话裁决：** SunnyNet 已经是一个功能极其完整的抓包/解密/驱动/证书/代理/脚本引擎，足以充当 SunnyPro Debugger 的**全部数据平面**（capture / decrypt / rules / replay / driver / cert / proxy / DNS / 脚本）；SunnyPro 应当**以 Go 包形式直接 import**（而非通过 50MB 的 C-ABI DLL）将 SunnyNet 嵌入 Wails Go 进程，自建 **会话存储层、搜索索引层、规则引擎编排层、事件桥接层** 这四个“需新建”模块，并补齐审计确认的若干 TLS 可观测性缺口（JA3/JA3S surface、SSLKEYLOGFILE 导出、pinning 失败建议、整机一致指纹编排），即可在不改动 SunnyNet 核心的前提下交付超越同类产品的桌面调试器。

**集成决策（最重要）：** 采用 **(a) 直接 Go 包导入**（`SunnyNet.NewSunny()`，包 `.../SunnyNet`，见 `test.go:10,17`），放弃 **(b) 预编译 C-ABI DLL**（`SunnyNet64.dll` + 202 个 `//export`）。理由：单一 Wails 二进制、免分发 50MB DLL、免 C-ABI 指针/句柄/缓冲手工编组、编译期强类型检查、与 Wails Go 后端同进程共享类型与生命周期（`test.go:129-237` 已演示强类型回调签名）。CGO 仍为必需（驱动层 WinDivert/NFAPI/TUN 带 `import "C"`，`test.go:3`，需 `CGO_ENABLED=1` + TDM-GCC，`README.md:74`）。

**性能与法律红线：** 后端持有全量数据 + 分页/虚拟滚动 + 大体积惰性分块 + 后端搜索索引 + 事件背压 + 抓包核心永不丢包；解密仅在用户显式授权后启用（本地 CA 生成/引导安装/代理自动配置/keylog 导入/P12 导入/按域名开关/TLS 诊断），对 cert-pinning/不可解密流量只给原因+诊断+合规上车建议，**绝不提供绕过模块**。

---

## B. SunnyNet 核心能力映射表 (Capability Map)

| 能力 | 对应包/文件 | API / 常量 | 支持程度 | 备注 |
|---|---|---|---|---|
| **HTTP/HTTPS 拦截** | `SunnyNet/ConnHTTP.go`、`SunnyNet/http.go`、`SunnyNet/SunnyNet.go` | `SetGoCallback(HttpCallback,...)` `:2229`；`ConnHTTP` 全套 getter/setter | 完整 | 请求/响应头体、状态码、改写、断点 `SetBreak` `ConnHTTP.go:169`、阻断 `StopRequest` `:210` |
| **WebSocket 拦截** | `SunnyNet/ConnWebsocket.go`、`wss.go` | `ConnWebSocket`：`Body/MessageType/SendToServer/SendToClient/Close` `:87/95/118/131/144` | 完整 | 双向注入、按帧类型发送；子消息需分页（前端职责，见 D） |
| **TCP 透明拦截** | `SunnyNet/ConnTCP.go` | `ConnTCP`：`Body/SendToServer/SendToClient/SetNewAddress/Close` `:204/158/181/145/123` | 完整 | 可改目标地址、双向注入 |
| **UDP 拦截** | `SunnyNet/ConnUDP.go`、`udp.go` | `ConnUDP`：`Body/SendToServer/SendToClient` `:85/90/99` | 完整 | 含 DNS over UDP 流量 |
| **HTTP/2 处理与指纹** | `src/public/h2Config.go` | 8 套 H2 指纹（Firefox/Opera/Safari_IOS/Chrome…）`:6-13`；`SetHTTP2Config` `ConnHTTP.go:113` | 完整(出站) | 含 ConnectionFlow/Priorities/Settings/PseudoHeaderOrder；ALPN `HTTP2NextProtos=[h11,h2]` `:16` |
| **HTTP/3 / QUIC** | `bogdanfinn/quic-go-utls` v1.0.4 `go.mod:36`；`quic-go/qpack` `:44`；`src/quicvarint/*` | — | **部分 / 预留** | 依赖已就绪，但主代理回调（HTTP/TCP/WS/UDP）无 HTTP/3 拦截入口；**需新建** 代理侧拦截 |
| **抓包模式：系统代理** | `SunnyNet/SunnyNet.go`、`Trisia/gosysproxy` `go.mod:6` | `SetIEProxy` `:2115` / `CancelIEProxy` `:2120` | 完整 | Windows 系统代理设置/还原 |
| **抓包模式：进程驱动 (Proxifier/NFAPI/Tun)** | `SunnyNet/SunnyNet.go`、`src/ProcessDrv/*` | `OpenDrive(0/1/2)` `:2249`（0=Proxifier,1=NFAPI,2=Tun，`test.go:65`）、`UnDrive` `:2240`、`Drive()` `:2280` | 完整 | 内置 `WinDivert{64,32}.sys`、`netfilter2.sys`、`nfapi.dll`（`src/Resource/...`） |
| **按进程名/PID 过滤** | `SunnyNet/SunnyNet.go` | `ProcessAddName/DelName/ALLName` `:2302/2295/2289`、`ProcessAddPid/DelPid` `:2316/2309`、`ProcessCancelAll` `:2323` | 完整 | 进程信息 `shirou/gopsutil` `go.mod:15` |
| **上游代理 / 链式代理** | `SunnyNet/SunnyNet.go`、`ConnHTTP/TCP` | `SetGlobalProxy` `:2125`；`ConnHTTP.SetAgent` `:365`、`ConnTCP.SetAgent` `:94` | 完整 | 支持 per-conn 代理覆盖 |
| **SOCKS5 服务端 + 鉴权** | `SunnyNet/SunnyNet.go` | `Socket5VerifyUser` `:2079`、`Socket5AddUser/DelUser` `:2087/2095`；`GetSocket5User()`（各 Conn） | 完整 | 内置 SOCKS5 用户体系 |
| **出站路由 IP / 网卡选择** | `SunnyNet/SunnyNet.go`、各 Conn | `SetOutRouterIP` `:2051`；`ConnHTTP/TCP.SetOutRouterIP` `:58/41` | 完整 | 多网卡出站绑定 |
| **CA 生命周期** | `src/Certificate/CertificateManager.go` | `CreateCA(...,bits,NotAfter)` `:401`（NotAfter=天 `:421`）、`ExportCA/KEY/Pub` `:483/488/493`、`ExportP12` `:523`、`GetCommonName` `:373` | 完整 | RSA 根 CA 自签叶子 `:443` |
| **CA 安装 / 导出（实例级）** | `SunnyNet/SunnyNet.go` | `InstallCert()` `:2131`、`ExportCert()` `:2103`、`SetCert(ManagerContext)` `:2136` | 完整 | 引导安装；合规边界见 E/H |
| **按域名证书规则 + mTLS** | `SunnyNet/CertManager.go`、`src/HttpCertificate/HttpCertificate.go` | `AddHttpCertificate(host,Cert,Rules)` `CertManager.go:26`；Rules 1/2/3 `:10-17`（仅发送/发送+解析/仅解析） | 完整 | 通配 `*`→`.*` `HttpCertificate.go:49` |
| **客户端证书导入 (P12)** | `src/Certificate/CertificateManager.go`、`certificate.go` | `LoadP12Certificate(path,pass)` `:128`；`software.sslmate.com/go-pkcs12` `go.mod:31` | 完整 | mTLS 发送角色 `HttpCertificate.go:28-39` |
| **反向客户端证书校验** | `src/Certificate/CertificateManager.go` | `AddClientAuth(int)` 5 档 `:290-315`、`AddCertPoolPath/Text` `:220/248` | 完整 | 设 `ClientCAs` |
| **选择性透传 (MustTcp)** | `SunnyNet/SunnyNet.go` | `MustTcp(open)` `:2044`、`SetMustTcpRegexp(list,Rules)` `:1998` | 完整 | 全局透传则正则失效；pinning 不可解时手动透传 |
| **出站 TLS 指纹 (cipher)** | `src/public/RandomTLS.go` | `SetRandomTLS(open)` `:1963`；26 cipher（TLS1.3/GREASE）`RandomTLS.go:8`、`GetTLSValues()` `:20` | 部分 | 仅 cipher 层，与 H2 帧未联动成整机指纹 → **需新建编排** |
| **uTLS / ClientHello 伪造** | `src/crypto/tls/u_*.go`、`src/tlsClient/tlsClient/ja3.go` | `GetSpecFactoryFromJa3String` `ja3.go:17`；`FingerprintClientHello` `u_fingerprinter.go:36` | 完整(出站) | 用于“模拟客户端指纹请求上游”，非回报下游指纹 |
| **下游 JA3/JA3S/TLS版本/cipher/证书链 surface** | `src/crypto/tls/conn.go`、`u_fingerprinter.go` | `ClientHello()` `conn.go:1521`→仅 SNI 被用（`SunnyNet.go:1146`） | **缺失 / 需新建** | 数据在 `ClientHelloMsg`，主回调零透出 |
| **SSLKEYLOGFILE / keylog 导出** | `src/crypto/tls/common.go` | `KeyLogWriter io.Writer` `:845`、`writeKeyLog()` `:1477` | **缺失 / 需新建** | 底层就绪，SunnyNet 从不设置（`grep` 零命中） |
| **pinning 失败识别 + 建议透传** | `SunnyNet/SunnyNet.go` | 仅 `s.Error("unknown certificate")` `:1195/1243` | **缺失 / 需新建** | 无“失败→自动建议透传” |
| **解压缩 (gzip/deflate/br/zstd)** | `src/Compress/main.go`；`klauspost/compress` `go.mod:14`、`andybalholm/brotli` `:7` | Compress 模块 | 完整 | 响应体自动解码 |
| **JSON 读写 / 改写** | `tidwall/gjson` `go.mod:19`、`sjson` `:20` | — | 完整 | 规则改写体内字段 |
| **Protobuf 解码** | `google.golang.org/protobuf` `go.mod:30` | — | 部分 | 库就绪；UI 友好解码视图 **需新建** |
| **脚本自动化引擎** | `SunnyNet/ScriptCodeEditServer.go`、`src/GoScriptCode/yaegi/*` | `IsScriptCodeSupported()` `:2184`、`SetScriptCall(log,save)` `:2330` | 完整 | 内嵌 Go 解释器 (yaegi)，热加载脚本 |
| **DNS 服务器设置** | `SunnyNet/SunnyNet.go` | `SetDnsServer(server)` `:2634` | 完整 | 自定义 DNS |
| **DNS 劫持 / Host 映射** | `SunnyNet/SunnyNet.go` | `SetHijack(fn func(Hijack) bool)` `:2639`；`tcpRules(...,dns...)` `:1289` | 部分 | 提供 hook；规则化 UI **需新建** |
| **断点 / 阻断 / Mock** | `SunnyNet/ConnHTTP.go` | `SetBreak` `:169`、`StopRequest(code,data,header)` `:210`、`UpdateURL` `:83` | 完整 | 改写请求/响应/URL/状态码 |
| **请求重放 (Replay)** | `ConnHTTP`/`ConnTCP`/`ConnWebSocket` 注入 API + 脚本引擎 | `SendToServer/SendToClient`、`SetRequestBody/SetResponseBody` | 部分 | 原语齐备；“构造-发送-收集”重放编排 **需新建** |
| **原始抓包 / pcap** | `google/gopacket` `go.mod:12` | — | 部分 | TUN 模式底层；pcap 导出 UI **需新建** |
| **导出 (会话/HAR/cURL)** | — | `SaveRawRequestData(path)` `ConnHTTP.go:343` | 部分 | 单请求原始落盘已有；HAR/cURL/批量导出 **需新建** |
| **会话存储与索引** | — | — | **缺失 / 需新建** | 列表摘要/大对象引用/全量检索是 SunnyPro 自建层（见 G） |

---

## C. API 可用性表 (真实 Go 签名)

> 所有签名取自审计语料与本次校验（`grep -n "^func"`）。`SetGoCallback` 注入四类强类型回调，回调内拿到对应 `Conn*` 接口。

### C.1 Sunny 生命周期 / 配置

| API | 签名 | 文件:行 |
|---|---|---|
| 创建实例 | `func NewSunny() *Sunny` | `test.go:17` |
| 启动 | `func (s *Sunny) Start() *Sunny` | `SunnyNet.go:2338` |
| 关闭 | `func (s *Sunny) Close() *Sunny` | `:2391` |
| 设端口 | `func (s *Sunny) SetPort(Port int) *Sunny` / `Port() int` | `:2176 / :2213` |
| 强类型回调注册 | `func (s *Sunny) SetGoCallback(httpCall func(ConnHTTP), tcpCall func(ConnTCP), wsCall func(ConnWebSocket), udpCall func(ConnUDP)) *Sunny` | `:2229` |
| 全局透传 | `func (s *Sunny) MustTcp(open bool)` | `:2044` |
| 正则透传 | `func (s *Sunny) SetMustTcpRegexp(RegexpList string, Rules bool) error` | `:1998` |
| 代理正则编译 | `func (s *Sunny) CompileProxyRegexp(Regexp string) error` | `:2021` |
| 出站路由 IP | `func (s *Sunny) SetOutRouterIP(RouterIP string) bool` | `:2051` |
| 出站随机 TLS | `func (s *Sunny) SetRandomTLS(open bool)` | `:1963` |
| 请求改写上限 | `func (s *Sunny) SetHTTPRequestMaxUpdateLength(max int64) *Sunny` | `:2191` |

### C.2 ConnHTTP（HTTP/HTTPS）

| 类别 | 签名（节选） | 文件:行 |
|---|---|---|
| 请求读取 | `URL() string` `:248`、`Method() string` `:273`、`Proto() string` `:262`、`GetRequestHeader() http.Header` `:284`、`GetRequestBody() []byte` `:295` | ConnHTTP.go |
| 请求改写 | `SetRequestBody([]byte) bool` `:306`、`SetRequestBodyIO(io.ReadCloser) bool` `:321`、`UpdateURL(string) bool` `:83` | |
| 响应读取 | `GetResponseHeader() http.Header` `:378`、`GetResponseBody() []byte` `:392`、`GetResponseCode() int` `:430`、`GetResponseProto() string` `:152` | |
| 响应改写 | `SetResponseBody([]byte) bool` `:403`、`SetResponseBodyIO(io.ReadCloser) bool` `:415`、`SetResponseCode(int) bool` `:441` | |
| 控制 | `SetBreak(bool)` `:169`、`StopRequest(int, any, ...http.Header)` `:210`、`SetDisplay(bool)` `:180`、`SetAgent(string, ...int) bool` `:365` | |
| 元数据 | `Context() int` `:183`、`MessageId() int` `:186`、`PID() int` `:190`、`Type() int` `:198`、`ClientIP() string` `:202`、`GetProcessName() string` `:146`、`ServerAddress() string` `:72`、`LocalAddress() string` `:64` | |
| 落盘/原始 | `SaveRawRequestData(string) bool` `:343`、`IsRawRequestBody() bool` `:354` | |
| TLS/H2 | `RandomCipherSuites()` `:79`、`SetHTTP2Config(string) bool` `:113` | |

### C.3 ConnTCP

| 签名 | 文件:行 |
|---|---|
| `Body() []byte` `:204`、`BodyLen() int` `:215`、`SetBody([]byte) bool` `:110` | ConnTCP.go |
| `SendToServer([]byte) bool` `:158`、`SendToClient([]byte) bool` `:181` | |
| `SetNewAddress(string) bool` `:145`、`SetAgent(string, ...int) bool` `:94`、`Close() bool` `:123` | |
| `RemoteAddress() string` `:89`、`LocalAddress() string` `:85`、`PID() int` `:81`、`GetProcessName() string` `:59` | |

### C.4 ConnUDP

| 签名 | 文件:行 |
|---|---|
| `Body() []byte` `:85`、`BodyLen() int` `:56`、`SetBody([]byte) bool` `:52` | ConnUDP.go |
| `SendToServer([]byte) bool` `:90`、`SendToClient([]byte) bool` `:99` | |
| `RemoteAddress() string` `:81`、`LocalAddress() string` `:77`、`PID() int` `:73`、`GetProcessName() string` `:44` | |

### C.5 ConnWebSocket

| 签名 | 文件:行 |
|---|---|
| `Body() []byte` `:87`、`MessageType() int` `:95`、`BodyLen() int` `:102`、`SetBody([]byte) bool` `:109` | ConnWebsocket.go |
| `SendToServer(MessageType int, []byte) bool` `:118`、`SendToClient(MessageType int, []byte) bool` `:131`、`Close() bool` `:144` | |
| `URL() string` `:76`、`Method() string` `:50`、`ClientIP() string` `:84`、`PID() int` `:73` | |

### C.6 证书 (Cert)

| API | 签名 | 文件:行 |
|---|---|---|
| 创建 CA | `CreateCA(Country,Organization,OrganizationalUnit,Province,CommonName,Locality string, bits, NotAfter int) bool` | CertificateManager.go:401 |
| 导出 | `ExportCA() string` `:483`、`ExportKEY() string` `:488`、`ExportPub() string` `:493`、`ExportP12(path,pass string) bool` `:523` | |
| 名称 | `GetCommonName() string` | `:373` |
| 加载 P12 | `LoadP12Certificate(Name, Password string) bool` | `:128` |
| 按域名 | `func (s *Sunny) AddHttpCertificate(host string, Cert *Certificate.CertManager, Rules uint8) bool` | SunnyNet/CertManager.go:26 |
| 实例 CA | `SetCert(ManagerContext int) *Sunny` `:2136`、`InstallCert() string` `:2131`、`ExportCert() []byte` `:2103` | SunnyNet.go |
| 客户端校验 | `AddClientAuth(int)` `:290`、`AddCertPoolPath/Text` `:220/248` | CertificateManager.go |

### C.7 代理 (Proxy) / SOCKS5

| API | 签名 | 文件:行 |
|---|---|---|
| 系统代理 | `SetIEProxy() bool` `:2115`、`CancelIEProxy() bool` `:2120` | SunnyNet.go |
| 全局上游代理 | `SetGlobalProxy(ProxyUrl string, outTime int) bool` | `:2125` |
| SOCKS5 鉴权 | `Socket5VerifyUser(bool) *Sunny` `:2079`、`Socket5AddUser(u,p string)` `:2087`、`Socket5DelUser(u string)` `:2095` | |

### C.8 驱动 (Driver)

| API | 签名 | 文件:行 |
|---|---|---|
| 开启驱动 | `OpenDrive(DevMode int) bool`（0=Proxifier,1=NFAPI,2=Tun） | `:2249` |
| 关闭 | `UnDrive()` `:2240`、`Drive() ProcessDrv.Dev` `:2280` | |
| 进程过滤 | `ProcessAddName/DelName/ALLName` `:2302/2295/2289`、`ProcessAddPid/DelPid` `:2316/2309`、`ProcessCancelAll` `:2323` | |

### C.9 DNS

| API | 签名 | 文件:行 |
|---|---|---|
| DNS 服务器 | `SetDnsServer(server string)` | `:2634` |
| 劫持 hook | `SetHijack(fn func(hijack Hijack) bool)` | `:2639` |

### C.10 脚本 (Script)

| API | 签名 | 文件:行 |
|---|---|---|
| 支持探测 | `IsScriptCodeSupported() bool` | `:2184` |
| 脚本回调 | `SetScriptCall(log GoScriptCode.LogFuncInterface, save GoScriptCode.SaveFuncInterface)` | `:2330` |
| 引擎 | yaegi 内嵌 Go 解释器 `src/GoScriptCode/yaegi/*`；编辑服务 `SunnyNet/ScriptCodeEditServer.go` | — |

### C.11 解压缩 (Compress)

| 能力 | 实现 | 文件:行 |
|---|---|---|
| gzip/deflate/zstd | `klauspost/compress` | go.mod:14；`src/Compress/main.go` |
| brotli | `andybalholm/brotli` | go.mod:7 |

---

## D. 架构总览 + 数据流

SunnyPro Debugger 为单一 Wails 应用：Go 后端进程内嵌 SunnyNet 引擎，自建 store/index/eventbus/bridge 四层；前端 **Vite + React + MUI**（已定；仍按 Next.js 的目录/路由/状态结构抽象组织，Electron 已排除、仅理论末选）。前端仅显示与交互，**永不**承载抓包核心逻辑。

```mermaid
flowchart TB
  subgraph Targets["被测目标 (用户自有/授权)"]
    APP["App / 浏览器 / 设备"]
  end

  subgraph GoProc["Wails Go 进程 (单一二进制, CGO)"]
    subgraph Engine["SunnyNet Engine (复用, 数据平面)"]
      CAP["Capture: 系统代理 / OpenDrive(Proxifier/NFAPI/Tun)"]
      TLS["TLS/Cert: CreateCA / AddHttpCertificate / MustTcp"]
      CB["SetGoCallback: ConnHTTP/TCP/WS/UDP"]
      SCRIPT["yaegi 脚本引擎"]
    end
    subgraph New["SunnyPro 自建层 (需新建)"]
      RULE["RuleEngine 规则编排<br/>断点/改写/Mock/重放"]
      EB["Event Bus + 背压<br/>(ring buffer, 丢 UI 不丢核心)"]
      STORE["Session Store<br/>SQLite 摘要 + 大对象引用(Badger/文件)"]
      IDX["Search Index<br/>SQLite-FTS5 倒排"]
      BRIDGE["API/Event Bridge<br/>分页 / 惰性体 / 大对象引用"]
    end
  end

  subgraph FE["前端 Vite+React+MUI (仅显示+交互)"]
    LIST["虚拟滚动列表 (仅摘要)"]
    DETAIL["详情: 体惰性分块拉取"]
    SEARCH["搜索框 → 调后端索引"]
  end

  APP -->|流量| CAP
  CAP --> TLS --> CB
  CB --> RULE
  RULE --> SCRIPT
  CB -->|事件| EB
  EB -->|批量 flush 100-500ms| STORE
  STORE --> IDX
  STORE --> BRIDGE
  IDX --> BRIDGE
  BRIDGE -->|分页摘要| LIST
  BRIDGE -->|按需 chunk| DETAIL
  SEARCH -->|查询| BRIDGE
  RULE -.改写/注入.-> CB
```

**数据流关键设计（对齐硬性性能规则）：**

1. **抓包核心不丢包：** SunnyNet 回调（`SetGoCallback` `:2229`）在 Go 协程内同步处理改写后立即返回，事件以**异步非阻塞**方式投递到 Event Bus 的 ring buffer；当前端慢或冻结时，丢弃的是 UI 刷新事件，**不影响**核心抓包与落盘。
2. **批量 flush：** Event Bus 以 100–500ms 窗口聚合后写入 Store 并推送前端，避免高频 IPC。
3. **大体积惰性：** 列表只持有摘要（method/url/status/size/time/processName，来自 `ConnHTTP.URL()/Method()/GetResponseCode()` 等）；请求/响应体**引用存储**（大对象进 Badger/文件，Store 仅留 key+size+sha）。1GB body 永不整体入前端，详情按 chunk range 拉取（复用 `GetResponseBody()/SetResponseBodyIO` 思路，前端走分块 API）。
4. **分页 + 虚拟滚动：** 10 万会话流畅滚动靠 backend cursor 分页；100 万会话靠后端索引检索（绝不前端全表扫描）。
5. **内存上限 + 落盘溢出：** Store 设内存 cap，超限自动 spill 到磁盘（SQLite + Badger），保证 1M 会话可检索而不 OOM。
6. **背压：** Event Bus 满时对 UI 通道采用 drop-oldest（仅 UI 通知），核心写入通道保证可靠落盘。

---

## E. 风险点 (Risks)

| 风险 | 说明 | 缓解 |
|---|---|---|
| **CGO 工具链** | 根包带 `import "C"`（`test.go:3`），须 `CGO_ENABLED=1`，Win 需 TDM-GCC v10.3.0（`README.md:74,122`），Android NDK clang，Linux 交叉 gcc（`LinuxALL.sh:21-26`） | CI 固化镜像；按平台单独流水线，不追求单机一键全平台 |
| **内核驱动 (.sys)** | `WinDivert{64,32}.sys`、`netfilter2.sys`、`nfapi.dll`（`src/Resource/...`）须随应用分发；.sys 需签名，易触发杀软 | 代码签名证书；首启引导用户放行；默认仅系统代理模式，驱动模式显式开启 |
| **管理员/Root 提权** | 加载驱动 + 设系统代理需管理员；Win7+ 提权 `src/Resource/winAdminRun.go:86` | UAC 引导；非提权时禁用驱动模式并提示 |
| **证书安装合规** | `InstallCert()` `:2131` 安装本地 CA | **必须**显式用户授权 + 引导式安装；**绝不**隐藏 CA/规避系统提示（法律红线） |
| **崩溃后系统代理还原** | `SetIEProxy` 改了系统代理，进程崩溃可能残留 | 启动写 watchdog/还原记录；崩溃后下次启动检测并调用 `CancelIEProxy()` `:2120`；进程退出 hook 强制还原 |
| **Go 版本锁定** | 支持 Win7 须 ≤ Go 1.20.x（`go.mod:3`、`README.md:122`），限制工具链升级 | SunnyPro 默认 Go 1.20 构建；若放弃 Win7 可升级，需产品决策 |
| **二进制体积** | DLL 已 50MB；直接 import 后 Wails 单体同样膨胀数十 MB | 可接受（换取免分发 DLL）；按平台裁剪 Full/Mini（`-tags mini`） |
| **HTTP/3 拦截** | 仅依赖就绪，主代理无 H3 入口（**需新建**） | 路线图后期实现；当前对 QUIC 流量给诊断+合规上车建议 |
| **下游指纹/keylog/pinning** | 三项 surface 缺失（**需新建**） | 见 B/H；keylog 仅本地导出、用户授权 |

### 跨平台能力矩阵 (feature × Win/Linux/macOS/Android)

| 能力 | Windows | Linux | macOS | Android |
|---|---|---|---|---|
| 系统代理 | ✅ `SetIEProxy` | ⚠️ 需平台适配 | ⚠️ 需平台适配 | N/A |
| Proxifier 驱动 (0) | ✅ | ⚠️ | ⚠️ | N/A |
| NFAPI 驱动 (1) | ✅ `netfilter2.sys` | ❌ | ❌ | ❌ |
| TUN 驱动 (2) | ✅ WinDivert | ✅ `songgao/water` | ⚠️ | ⚠️ (root) |
| CA 生成/导出 | ✅ | ✅ | ✅ | ✅ |
| CA 安装引导 | ✅ | ⚠️ 手动 | ⚠️ 钥匙串 | ⚠️ 用户 CA 受限 |
| 构建产物 | DLL (`Build*.bat`) | `.so` (`Linux*.sh`) | `.dylib` (`MacOs_*.sh`) | `.so`→jniLibs (`BuildAndroid*.bat`)，**无 `.aar`** |
| Wails 桌面壳 | ✅ | ✅ | ✅ | ❌ (移动端非 Wails) |

> Android 由外部工程消费 `.so`；SunnyPro 桌面壳聚焦 Win/Linux/macOS，移动端为后续独立形态。

---

## F. 二次开发集成方案

### F.1 集成方式裁决：直接 Go 包导入 (a) ＞ C-ABI DLL (b)

| 维度 | (a) 直接 import Go 包 ✅ 推荐 | (b) 预编译 C-ABI DLL |
|---|---|---|
| 入口 | `SunnyNet.NewSunny()`（`test.go:17`），包 `.../SunnyNet` | `SunnyNet64.dll` + 202 个 `//export` |
| 产物 | 单一 Wails 可执行文件 | Wails 二进制 + 50MB DLL |
| 事件 | 强类型 `SetGoCallback(...)` `:2229` | C-ABI 指针/handle 手工 marshal |
| 类型安全 | 编译期检查 | 运行期 ABI，易错 |
| 生命周期 | 与 Wails Go 后端同进程共享 | 跨边界，回调编组复杂 |

**结论：** Wails 后端本就是 Go，直接 import 免 C-ABI 编组、单一二进制、强类型。CGO 仍必需（驱动层）。

### F.2 SunnyPro Go 模块/包布局（建议）

```
sunnypro/
├── go.mod                      # require github.com/qtgolang/SunnyNet (直接 import)
├── main.go                     # Wails app bootstrap
├── internal/
│   ├── engine/                 # SunnyNet 适配器：封装 NewSunny/Start/Close/OpenDrive/SetCert
│   │   ├── adapter.go          #   统一启动/停止/驱动/证书生命周期
│   │   └── callbacks.go        #   SetGoCallback → 转 SessionModel 投递 EventBus
│   ├── store/                  # 会话存储 (SQLite 摘要 + Badger/文件 大对象引用)
│   │   ├── meta.go             #   SQLite: 摘要行 + cursor 分页
│   │   └── blob.go             #   大对象引用存储 (key+size+sha)，惰性 chunk 读
│   ├── index/                  # 搜索索引 (SQLite-FTS5 倒排)
│   ├── ruleengine/             # 断点/改写/Mock/重放 编排 (调用 yaegi 脚本)
│   ├── eventbus/               # ring buffer + 背压 + 100-500ms 批量 flush
│   ├── certux/                 # CA 引导/keylog 导入(需新建)/P12 导入/按域名开关
│   └── bridge/                 # Wails binding: 分页 API / 惰性体 API / 事件推送
└── frontend/                   # Vite + React + MUI (已定, 仅显示+交互)
```

### F.3 统一 SessionModel（前端消费的会话结构草图）

```go
// SessionModel：列表只传摘要字段；体经引用按需拉取，绝不全量进前端。
type SessionModel struct {
    ID          uint64       `json:"id"`            // 全局自增
    Kind        string       `json:"kind"`          // "http" | "ws" | "tcp" | "udp"
    Time        int64        `json:"time"`          // 起始时间 (ms)
    Duration    int64        `json:"durationMs"`    // 耗时
    PID         int          `json:"pid"`           // ConnHTTP.PID() :190
    ProcessName string       `json:"processName"`   // GetProcessName() :146
    ClientIP    string       `json:"clientIp"`      // ClientIP() :202
    ServerAddr  string       `json:"serverAddr"`    // ServerAddress() :72

    // --- HTTP/WS 摘要 (列表展示) ---
    Method   string `json:"method,omitempty"`       // Method() :273
    URL      string `json:"url,omitempty"`          // URL() :248
    Proto    string `json:"proto,omitempty"`        // Proto() :262
    Status   int    `json:"status,omitempty"`       // GetResponseCode() :430
    ReqSize  int64  `json:"reqSize"`
    RespSize int64  `json:"respSize"`
    MimeType string `json:"mimeType,omitempty"`

    // --- 体引用 (惰性, 大对象不入列表) ---
    ReqBodyRef  *BlobRef `json:"reqBodyRef,omitempty"`
    RespBodyRef *BlobRef `json:"respBodyRef,omitempty"`

    // --- TLS 诊断 (部分需新建 surface) ---
    TLS *TLSInfo `json:"tls,omitempty"`

    // --- TCP/UDP/WS 子消息 (分页, 不内联) ---
    SubMsgCount int    `json:"subMsgCount,omitempty"` // 走 /sessions/{id}/messages?cursor=
    Note        string `json:"note,omitempty"`        // GetNote() / SetNote()

    State string `json:"state"` // "capturing"|"complete"|"blocked"|"replayed"|"tunneled"
}

type BlobRef struct {
    Key      string `json:"key"`
    Size     int64  `json:"size"`
    SHA256   string `json:"sha256"`
    Encoding string `json:"encoding"` // gzip/br/zstd/identity (src/Compress)
    Chunked  bool   `json:"chunked"`  // true → 前端按 range 拉取
}

type TLSInfo struct {
    SNI        string `json:"sni"`                  // conn.go:1533 (已有)
    ALPN       string `json:"alpn"`                 // SunnyNet.go:1168 (内部已有→需 surface)
    Version    string `json:"version,omitempty"`    // 需新建
    Cipher     string `json:"cipher,omitempty"`     // 需新建
    JA3        string `json:"ja3,omitempty"`        // 需新建 (u_fingerprinter.go)
    JA3S       string `json:"ja3s,omitempty"`       // 需新建
    Issuer     string `json:"issuer,omitempty"`     // 需新建
    SAN        []string `json:"san,omitempty"`      // 需新建
    NotAfter   int64  `json:"notAfter,omitempty"`   // 需新建
    Decryptable bool  `json:"decryptable"`          // pinning 失败→false+诊断 (需新建)
    Diagnostic string `json:"diagnostic,omitempty"` // 不可解原因 + 合规上车建议
}
```

---

## G. 存储与索引选型

### G.1 选型裁决

| 层 | 选型 | 备选 | 裁决理由（对齐性能目标） |
|---|---|---|---|
| 会话摘要 + 元数据 | **SQLite** | Badger / Bolt | 需要二级索引、范围查询、cursor 分页、SQL 过滤（按 host/status/method/pid）；Bolt/Badger 是 KV，做条件查询要自建索引，反而复杂。SQLite 单文件、嵌入、WAL 写并发足够，100 万行分页+过滤成熟稳定。 |
| 大对象 (body) | **Badger 或 文件 + 引用** | SQLite BLOB | 1GB body 不进 SQLite（page 膨胀、vacuum 痛）；用 Badger/文件按 key 顺序写，Store 仅存 `BlobRef`（key+size+sha+encoding）。支持 chunk range 读，配合惰性分块拉取与内存 cap 自动 spill。 |
| 全文检索 | **SQLite-FTS5** | Bleve / 自建倒排 | 与摘要库同进程同事务、零额外依赖、倒排+前缀+短语查询足够覆盖 URL/header/body 文本；Bleve 体积大且需独立索引同步；自建倒排维护成本高。1M 会话靠 FTS5 后端检索，绝不前端扫描。若后续需复杂相关性/中文分词增强，再评估 Bleve 作为可插拔后端。 |

### G.2 性能映射

- **10 万滚动：** SQLite cursor 分页 + 前端虚拟滚动 → 仅取可视窗口摘要。
- **100 万可搜索不 OOM：** FTS5 倒排命中后再回表取摘要分页，全程后端，内存可控。
- **1GB body 不整体入前端：** BlobRef + chunk range API。
- **内存 cap + 落盘溢出：** Store 内存 LRU 缓存热摘要，冷数据落 SQLite/Badger。

---

## H. 不破坏原能力的保证 (Do-Not-Break) + MIT 许可

### H.1 Do-Not-Break 清单

1. **不修改 SunnyNet 核心包**：以 import + 适配器（`internal/engine`）封装，新增能力放在 SunnyPro 自建层；core 升级走 go.mod 版本号。
2. **保留全部回调签名**：`SetGoCallback(httpCall, tcpCall, wsCall, udpCall)`（`:2229`）不包装成丢字段的简化模型。
3. **保留全部抓包模式**：系统代理 + `OpenDrive(0/1/2)` 三驱动均暴露给 UI。
4. **保留证书/透传/指纹原语**：`CreateCA/AddHttpCertificate/MustTcp/SetRandomTLS/SetHTTP2Config` 全部可达。
5. **保留脚本引擎**：yaegi 脚本能力（`SetScriptCall` `:2330`）作为高级规则后端，不被自建 ruleengine 取代而是协同。
6. **不丢包优先**：任何 UI/存储改造都不得在 SunnyNet 回调路径引入阻塞或异常吞噬。
7. **新建能力增量挂载**：JA3/keylog/pinning-surface 通过 fork-free 的回调扩展或最小 patch 实现，优先走“读 `ClientHelloMsg` 旁路 + 设置 `KeyLogWriter`”而非改协议栈。
8. **合规边界硬保证**：所有解密能力仅在用户显式授权后启用；不实现任何绕过/静默/隐藏模块。

### H.2 MIT 许可保留（强制）

- SunnyNet 为 **MIT License，Copyright (c) 2025 秦天**（`LICENSE:1-3`）。
- SunnyPro **必须**在分发物中保留 MIT 声明与「秦天」署名（`LICENSE:7`：所有副本或重要部分须含版权与许可声明）。
- MIT 允许闭源再分发与销售，但**核心 MIT 授权本身不可剥离/重新许可**；按「原样」提供、无担保（`LICENSE:9`）。
- 操作要求：在 SunnyPro 的 `LICENSES/`、关于页、安装包 NOTICE 中内置 SunnyNet 的 MIT 全文与署名。

---

## I. 分阶段落地路线图（映射 6 个交付阶段）

| 阶段 | 主题 | 关键交付（引用既有能力 / 标注需新建） |
|---|---|---|
| **P1 内核打通** | Wails + SunnyNet 直 import | `NewSunny→Start→SetGoCallback→Close` 跑通；系统代理 + `OpenDrive` 三驱动；`internal/engine` 适配器；崩溃后 `CancelIEProxy` 还原 watchdog；保留 MIT/署名 |
| **P2 数据平面** | Store + Index + EventBus | **需新建** SQLite 摘要 + Badger 大对象引用 + FTS5 索引 + ring-buffer 背压 + 100-500ms 批量 flush；SessionModel 落地；不丢包验证 |
| **P3 前端骨架** | Vite+React+MUI 列表+详情 | 虚拟滚动（仅摘要）+ cursor 分页 + 体惰性 chunk 拉取 + 后端搜索框；1GB body 不入前端验证 |
| **P4 解密 UX** | 合规授权式解密 | 已有：`CreateCA/InstallCert/AddHttpCertificate/Rules/LoadP12Certificate`；**需新建**：SSLKEYLOGFILE/keylog 导出（`KeyLogWriter` `common.go:845`）、JA3/JA3S/版本/cipher/证书链 surface、pinning 失败诊断+合规上车建议、per-domain HTTPS 开关 UI |
| **P5 规则与自动化** | RuleEngine + 脚本 + 重放 | **需新建** 断点/改写/Mock 规则编排（基于 `SetBreak/StopRequest/UpdateURL/SetRequestBody`）；接入 yaegi（`SetScriptCall`）；重放编排（基于 `SendToServer/SetResponseBodyIO`）；整机一致指纹编排（RandomTLS cipher + h2Config 联动，`u_parrots.go`）—— **需新建** |
| **P6 导出与扩展** | HAR/cURL/pcap + HTTP/3 | **需新建** HAR/cURL/批量导出（扩展 `SaveRawRequestData`）、pcap 导出（`gopacket`）、Protobuf 友好解码视图、HTTP/3 代理拦截（依赖 `quic-go-utls` 就绪，主代理入口 **需新建**） |

---

### 附录：关键文件索引

引擎与回调：`SunnyNet/SunnyNet.go`、`SunnyNet/ConnHTTP.go`、`ConnTCP.go`、`ConnUDP.go`、`ConnWebsocket.go`、`SunnyNet/CertManager.go`、`SunnyNet/ScriptCodeEditServer.go`。
证书/TLS：`src/Certificate/CertificateManager.go`、`src/Certificate/certificate.go`、`src/HttpCertificate/HttpCertificate.go`、`src/crypto/tls/common.go`、`conn.go`、`u_fingerprinter.go`、`src/tlsClient/tlsClient/ja3.go`、`src/public/RandomTLS.go`、`h2Config.go`。
解压：`src/Compress/main.go`。脚本：`src/GoScriptCode/yaegi/*`。
构建/许可：`go.mod`、`LICENSE`、`README.md`、`BuildLibrary/*.{bat,sh}`、`test.go`、`api.go`、`src/Resource/WinDivert/`、`src/Resource/nfapi/`、`src/ProcessDrv/`。
