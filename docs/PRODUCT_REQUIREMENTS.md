# SunnyPro Debugger — 产品需求文档 (PRD)

> 版本：v1.0（草案）
> 日期：2026-06-22
> 基座：`github.com/qtgolang/SunnyNet`（`go.mod:1`，`go 1.20`）
> 桌面壳：Wails（直接 import Go 包，见 `audit:build-deps-integration` 集成决策）；前端 **Vite + React + TypeScript + MUI**（已定；按 Next.js 的目录/路由/状态结构抽象组织，Electron 已排除）。
> 架构铁律：**所有抓包/解密/规则/重放/驱动/证书/代理/存储/索引由 Go 后端（SunnyNet）完成；JS 仅负责展示与交互，绝不承载核心抓包逻辑。**

---

## 文档约定

### 需求优先级与编号

- **必须（MUST）**：MVP 不可缺，缺失即视为产品不达标。
- **应（SHOULD）**：强烈建议，可延后到次版本但需登记。
- **可（MAY）**：增强项，资源允许时实现。

需求 ID 形如 `PRD-<域>-NNN`，全局唯一、稳定、可被测试用例与 CI 反向引用。

### 后端支撑标注

每条主要功能标注 **后端支撑**：

- **[现成]**：SunnyNet 代码库已实现，引用 `file:line`。
- **[需新建]**：审计确认 SunnyNet 不提供或仅底层就绪、上层未串联，需 SunnyPro 新建。
- **[就绪/预留]**：依赖/底层存在但主流程未接入（如 HTTP/3、keylog）。

### 合规交叉引用

凡涉及证书、解密、抓包授权、远程访问、敏感字段、凭据者，均交叉引用 `docs/SECURITY_BOUNDARIES.md`（标注 `→ SEC-BOUNDARY`）。**本产品仅用于用户自有设备/应用、企业授权测试、API 调试、自动化测试、安全研究；严禁静默抓包、绕过授权、绕过第三方证书固定、窃取凭据、隐蔽安装 CA、规避操作系统安全提示。**

> 说明：`docs/SECURITY_BOUNDARIES.md` 在本仓库当前**尚未创建（需新建）**；本 PRD 中所有 `→ SEC-BOUNDARY` 引用均指向该待建文档，其编写为 P0 前置依赖。

---

## 1. 产品定位与目标用户

### 1.1 定位

SunnyPro Debugger 是一款构建在 SunnyNet 之上的**现代化抓包 / 调试桌面工具**，在 UI、性能、自动化、解密体验、规则系统与开发者工效上对标并超越 Fiddler / Charles / mitmproxy / Proxyman / HTTP Toolkit。

### 1.2 目标用户

- 客户端 / 服务端 / 全栈开发者（API 调试、Mock、联调）。
- 测试工程师（自动化、弱网、回归、断言）。
- 安全研究人员（**仅授权范围**，`→ SEC-BOUNDARY`）。
- 移动端开发者（经代理抓自有设备流量）。

### 1.3 需求

- **PRD-POS-001（必须）** 产品首次启动必须展示法律边界与授权声明，用户确认后方可使用（`→ SEC-BOUNDARY`）。后端支撑：[需新建]（首启流程）。
- **PRD-POS-002（必须）** 产品必须在「关于」页保留 SunnyNet 的 MIT 许可与「Copyright (c) 2025 秦天」署名（`LICENSE:1-3,7`）。后端支撑：[现成]（许可文件已在仓库）。
- **PRD-POS-003（应）** 产品应支持中文 / 英文双语 UI，技术标识符保持英文。

### 1.4 竞品对比表

| 能力维度 | Fiddler | Charles | mitmproxy | Proxyman | HTTP Toolkit | **SunnyPro（目标）** | 后端支撑 |
|---|---|---|---|---|---|---|---|
| 多协议（HTTP/2/WS/TCP/UDP） | 部分 | 部分 | 强 | 强 | 部分 | **全（含原始 TCP/UDP/TLS-TCP）** | [现成] `test.go:102/129/152/181/207` |
| 系统/反向/透明/驱动抓包 | 系统代理 | 系统代理 | 透明/反代 | 系统代理 | 驱动+代理 | **代理+反代+NFAPI+Proxifier+WinDivert/Tun** | [现成] `test.go:65 OpenDrive(0/1/2)` |
| 进程级过滤 | 弱 | 无 | 无 | macOS强 | 强 | **进程/PID/域/IP/端口** | [现成] `audit:drivers-proxy-net` |
| HTTPS 解密 UX | 中 | 中 | 中 | 强 | 强 | **CA一键+按域开关+诊断+mTLS+keylog** | [现成+需新建]（见 §4） |
| 客户端指纹（JA3/uTLS） | 无 | 无 | 部分 | 无 | 无 | **出站指纹模拟+握手信息透出** | [现成出站+需新建透出] |
| 协议解码（protobuf/gRPC/GraphQL） | 弱 | 中 | 强 | 强 | 中 | **全 + protobuf schema/猜测** | [现成+需新建]（见 §5） |
| 规则系统 | 中 | 中 | 脚本 | 强 | 强 | **分组/优先级/多匹配/多动作/弱网** | [现成+需新建]（见 §10） |
| 重放 / Composer | 中 | 中 | 强 | 强 | 强 | **单/批/并发/带断点 + 集合** | [现成请求构造+需新建编排] |
| 自动化（API/MCP/CLI） | 弱 | 弱 | 强（脚本） | 中 | 中 | **MCP + REST + SSE/WS + CLI** | [需新建] |
| 性能（10万会话流畅） | 弱 | 中 | 中 | 强 | 中 | **虚拟滚动+后端分页+磁盘溢写** | [需新建]（见 §16） |
| HTTP/3 / QUIC | 无 | 部分 | 部分 | 部分 | 部分 | **预留接口** | [就绪/预留] `go.mod:36` |

---

## 2. 协议支持

后端支撑总览：主代理回调路径为 HTTP / TCP / WebSocket / UDP 四类（`test.go:102/129/152/181/207`）。

| 协议 | 支持级别 | 后端支撑 | 说明 |
|---|---|---|---|
| HTTP/1.x | 必须 | [现成] `ConnHTTP` `test.go:102` | 完整拦截/改包 |
| HTTPS | 必须 | [现成] TLS 解密栈（§4） | 按域名开关 |
| HTTP/2 | 必须 | [现成] `src/public/h2Config.go:6-13` | 8 套 H2 指纹 |
| WebSocket / WSS | 必须 | [现成] `ConnWebSocket` `test.go:152` | 子消息分页（§7） |
| TCP / TLS-TCP | 必须 | [现成] `ConnTCP` `test.go:129` | 原始字节流 |
| UDP | 必须 | [现成] `ConnUDP` `test.go:181` | 数据报 |
| DNS | 应 | [现成] DNS 解析/路由（`audit:drivers-proxy-net`），Port 853 透传 `SunnyNet.go:1106` | 本地/远端解析 |
| DoH | 应 | [需新建] UI 层接入 | DNS over HTTPS 配置 |
| HTTP/3 / QUIC | 可（预留） | [就绪/预留] `bogdanfinn/quic-go-utls v1.0.4 go.mod:36`、`quic-go/qpack go.mod:44`、`src/quicvarint/` | 主代理回调**无 HTTP/3 拦截入口**，仅指纹客户端侧就绪 |

需求：

- **PRD-PROTO-001（必须）** 必须在四类回调（HTTP/TCP/WS/UDP）上完整呈现请求/响应/报文，不得丢弃任一类型。后端支撑：[现成]。
- **PRD-PROTO-002（必须）** HTTP/2 流量必须标注协议版本与是否走 H2。后端支撑：[现成] `h2Config.go`。
- **PRD-PROTO-003（应）** DNS 与 DoH 解析行为必须在「代理与路由」面板可配置（§11）。后端支撑：[现成 DNS / 需新建 DoH UI]。
- **PRD-PROTO-004（可）** 必须提供 HTTP/3 的**预留接口与状态说明**，明确标注「就绪/预留，非现成拦截特性」，不得在 UI 暗示已支持 HTTP/3 抓包。后端支撑：[就绪/预留]。

---

## 3. 抓包模式

后端支撑：驱动层 `test.go:65 OpenDrive(0/1/2)` = Proxifier / NFAPI / Tun；系统代理 `Trisia/gosysproxy go.mod:6`；WinDivert `src/Resource/WinDivert/`；NFAPI `src/Resource/nfapi/`；TUN `songgao/water go.mod:16`。

| 模式 | 平台 | 后端支撑 | 诚实限制 |
|---|---|---|---|
| 显式代理（监听端口） | 全平台 | [现成] | 应用需手动配置代理 |
| 系统代理开关 | Win/macOS/Linux | [现成] `gosysproxy` | 退出/崩溃须自动还原（§15） |
| 反向代理 | 全平台 | [现成] `audit:drivers-proxy-net` | 需配置上游目标 |
| 透明/驱动（NFAPI） | Windows | [现成] `OpenDrive(1)`，`netfilter2.sys` | 需管理员+内核驱动签名，易触发杀软 |
| 驱动（WinDivert/Tun） | Windows | [现成] `OpenDrive(2)`，`WinDivert64/32.sys` | 需管理员，.sys 须签名 |
| Proxifier 模式 | Windows | [现成] `OpenDrive(0)` | 依赖外部 Proxifier |
| 透明/TUN | macOS/Linux | [现成] `water` TUN、`Linux*.sh`/`MacOs_*.sh` 构建 | 需 root/授权；内核驱动级进程过滤能力弱于 Win |
| 移动端经代理 | iOS/Android | [现成]（设备指向本机代理） | 仅自有设备；HTTPS 需装 CA（§4，`→ SEC-BOUNDARY`） |

需求：

- **PRD-CAP-001（必须）** 必须支持显式代理监听端口的启动/停止，端口可配。后端支撑：[现成] `SunnyNetStart` `api.go`。
- **PRD-CAP-002（必须）** 系统代理开关必须可一键开/关，并在 UI 实时显示当前系统代理状态。后端支撑：[现成] `gosysproxy`。
- **PRD-CAP-003（必须）** 开启内核驱动模式前必须显式提示需要管理员权限及驱动签名风险，用户确认后再提权。后端支撑：[现成提权] `src/Resource/winAdminRun.go:86`；[需新建] 风险提示 UI。`→ SEC-BOUNDARY`。
- **PRD-CAP-004（必须）** macOS/Linux 抓包能力须**诚实标注限制**（如进程级过滤弱、需 root），不得宣称与 Windows 驱动等价。后端支撑：[现成] 跨平台构建脚本。
- **PRD-CAP-005（必须）** 必须支持按**进程名 / PID / 域名 / IP / 端口**过滤抓包范围。后端支撑：[现成] 进程信息 `shirou/gopsutil go.mod:15`，过滤 `audit:drivers-proxy-net`。
- **PRD-CAP-006（应）** 移动端经代理须提供二维码/向导引导设备配置代理与安装 CA（`→ SEC-BOUNDARY`）。后端支撑：[需新建] 向导。
- **PRD-CAP-007（必须）** 严禁任何静默/隐蔽抓包模式；所有抓包模式启动时必须有可见状态指示器（§15）。`→ SEC-BOUNDARY`。后端支撑：[需新建]。

---

## 4. HTTPS / TLS 解密

> **合规前置：所有解密能力仅在用户显式授权后启用；不实现证书固定绕过、隐蔽 CA 安装、规避系统安全提示。证书固定/不可解密流量仅展示原因+诊断+合规接入建议，绝无绕过模块。** `→ SEC-BOUNDARY`。

### 4.1 CA 生命周期

后端支撑：[现成] `CreateCA` `src/Certificate/CertificateManager.go:401`（`bits`=RSA位数 `:405`；`NotAfter`=天 `:421`；根CA `IsCA:true` `:422`）；导出 `ExportCA :483 / ExportKEY :488 / ExportPub :493 / ExportP12 :523`；查询 `GetCommonName :373`；设全局根 CA `Sunny.SetCert SunnyNet.go:2136`。

- **PRD-DEC-001（必须）** 必须能本地生成自有 CA（可配置 RSA 位数、有效期天数、CN/O/OU/C/ST/L）。后端支撑：[现成] `CreateCA :401`。
- **PRD-DEC-002（必须）** 必须支持导出 CA 为 `.cer`/PEM、私钥、公钥、`.p12`（带密码）。后端支撑：[现成] `ExportCA/KEY/Pub/P12 :483/:488/:493/:523`。
- **PRD-DEC-003（必须）** 必须提供各 OS（Windows/macOS/Linux/iOS/Android）的**证书安装引导**（图文/分步），并明确「需用户手动信任」。严禁隐蔽安装。后端支撑：[需新建] 引导 UI；`→ SEC-BOUNDARY`。
- **PRD-DEC-004（应）** 应自动检测 CA 是否已被系统信任，并在未信任时给出引导。后端支撑：[需新建] 信任探测。

### 4.2 按域名解密开关 + mTLS

后端支撑：[现成] `AddHttpCertificate` `SunnyNet/CertManager.go:26`；规则 `HTTPCertRules_Request=1/ResponseAndRequest=2/Response=3` `:10-17`；mTLS 客户端证书 `LoadP12Certificate CertificateManager.go:128`、`AddClientAuth :290`；通配 `*`→`.*` `HttpCertificate.go:49`。

- **PRD-DEC-005（必须）** 必须支持**按域名**开/关 HTTPS 解密（含通配符）。后端支撑：[现成] `AddHttpCertificate`+`MustTcp`（透传不解密 `SunnyNet.go:2044`）。
- **PRD-DEC-006（必须）** 必须支持导入 P12 **客户端证书（mTLS）**用于向上游发送。后端支撑：[现成] `LoadP12Certificate :128`、Request 规则 `HttpCertificate.go:28-39`。
- **PRD-DEC-007（应）** 应支持选择性透传（不解密）指定域名/正则。后端支撑：[现成] `SetMustTcpRegexp SunnyNet.go:1998`（已全局 MustTcp 时正则无效 `Api/SunnyNet.go:1330`）。

### 4.3 SSLKEYLOGFILE / keylog

后端支撑：[就绪/预留] 底层 `KeyLogWriter io.Writer`+`writeKeyLog()` 存在（`src/crypto/tls/common.go:845/:1477/:952`），但 SunnyNet **从不设置**（`SunnyNet/` 包 `grep KeyLogWriter|SSLKEYLOGFILE|keylog` 零命中）。

- **PRD-DEC-008（应）** 应支持**导入/写出 SSLKEYLOGFILE（keylog）**以解密第三方工具流量或导出会话密钥。后端支撑：[需新建]（接 `io.Writer` 到 `tlsConfig.KeyLogWriter` + 开关 API，底层就绪、工作量小，`common.go:845`）。`→ SEC-BOUNDARY`（密钥导出须脱敏与权限提示）。

### 4.4 握手信息透出（关键差距）

后端支撑：[需新建]。`ClientHello()` 存在 `src/crypto/tls/conn.go:1521`，但主回调仅用 SNI（`SunnyNet.go:1146`）+ ALPN 内部回填（`:1168`）；**TLS 版本/cipher/JA3/JA3S/证书链/issuer/SAN/expiry 在主回调零字段 surface**（数据在 `ClientHelloMsg` + `u_fingerprinter.go:36/45/62`）。

- **PRD-DEC-009（应）** 每条 TLS 会话详情应展示：**SNI、ALPN、TLS 版本、cipher、JA3、JA3S、证书链、issuer、SAN、有效期(expiry)**。后端支撑：[需新建]（surface 数据到回调；SNI/ALPN [现成内部可用]）。
- **PRD-DEC-010（可）** 可提供出站客户端指纹模拟（JA3/uTLS/H2）。后端支撑：[现成出站] `SetRandomTLS SunnyNet.go:1963`、`RandomTLS.go:8`、`h2Config.go`、`tlsClient/ja3.go:17`；[需新建] 整机一致指纹编排（cipher 与 H2 帧当前独立未联动）。

### 4.5 证书错误 / 不可解密诊断

后端支撑：[现成] pinning 失败按错误串识别 `"unknown certificate"` `SunnyNet.go:1195/1243`，但**无「pinning 失败→自动透传」逻辑**（仅 `len(bs)==0` 兜底透传 `:1236-1240`）。

- **PRD-DEC-011（必须）** 遇证书固定/不可解密时，必须展示**原因清单 + 诊断信息 + 合规接入建议**，**绝不提供绕过模块**。原因清单至少含：证书固定（pinning）、不受信任 CA、不支持的 TLS 版本、客户端拒绝、QUIC/HTTP3 未拦截、纯 TCP 透传(MustTcp)。后端支撑：[现成识别 + 需新建诊断 UI]。`→ SEC-BOUNDARY`。
- **PRD-DEC-012（应）** 可建议（非自动执行）将固定域名加入透传清单以减少噪声；用户确认后执行。后端支撑：[现成] `SetMustTcpRegexp`。

---

## 5. 解码

后端支撑：[现成] 解压 `klauspost/compress go.mod:14`（gzip/deflate/zstd）、`andybalholm/brotli go.mod:7`；JSON `tidwall/gjson/sjson go.mod:19/20`；protobuf `google.golang.org/protobuf go.mod:30`。其余格式化/猜测多为前端展示或 [需新建] 后端解析。

| 解码项 | 级别 | 后端支撑 |
|---|---|---|
| gzip / deflate / zlib / br / zstd / chunked | 必须 | [现成] `klauspost/compress`、`brotli`；chunked 由 HTTP 栈处理 |
| 字符集（UTF-8/GBK/…） | 必须 | [现成] `golang.org/x/text go.mod:22-29` + 规则编码 utf8/gbk/base64/hex（§10） |
| base64 / url / hex 编解码 | 必须 | [需新建]（工具箱，§13） |
| JSON / XML / HTML / CSS / JS 格式化 | 必须 | [现成 JSON / 需新建其余]，前端 Monaco 渲染 |
| protobuf：raw 解析 | 必须 | [现成] `protobuf go.mod:30`；raw 解码 `audit:decode-protobuf` |
| protobuf：schema 解析 | 应 | [需新建] 导入 `.proto`/FileDescriptor |
| protobuf：字段猜测 | 应 | [需新建] 无 schema 时类型推断 |
| multipart/form-data | 必须 | [需新建] 解析展示 |
| GraphQL | 应 | [需新建] query/variables 美化 |
| gRPC | 应 | [需新建]（基于 protobuf + HTTP/2 帧） |
| SSE（text/event-stream） | 应 | [需新建] 事件流分帧 |
| Socket.IO | 可 | [需新建] 基于 WS 解析 |

需求：

- **PRD-DECODE-001（必须）** 必须自动按 `Content-Encoding`/`Transfer-Encoding` 解压并在详情中可切换「原始/解码」视图。后端支撑：[现成]。
- **PRD-DECODE-002（必须）** 大响应体解码必须**惰性/分块**，不得整体载入前端（§16）。后端支撑：[需新建] 分块接口。
- **PRD-DECODE-003（应）** protobuf 必须支持 raw 解析；导入 schema 后按字段名展示；无 schema 时给出猜测并标注「推断」。后端支撑：[现成 raw / 需新建 schema+猜测]。

---

## 6. 会话列表与详情

### 6.1 列表

- **PRD-LIST-001（必须）** 列表必须支持**虚拟滚动 + 后端分页**，10 万会话滚动流畅，不向前端传全量（§16）。后端支撑：[需新建] 分页+索引。
- **PRD-LIST-002（必须）** 列必须可配置，至少含：#、时间、方法、协议、状态码、Host、Path、Query、Content-Type、请求大小、响应大小、耗时、客户端IP、进程名、PID、TLS版本、备注。后端支撑：[现成元数据 / 需新建列管理]。
- **PRD-LIST-003（应）** 列表应支持分组（按 Host/进程/类型/状态）、树视图（按域名/路径层级）。后端支撑：[需新建]。
- **PRD-LIST-004（应）** 应提供时间线/瀑布图（waterfall）与统计面板（请求数、错误率、流量、Top域名/Top进程）。后端支撑：[需新建] 后端聚合。
- **PRD-LIST-005（应）** 应支持收藏、备注、标记颜色、批量操作（删除/导出/重放/加规则）。后端支撑：[需新建]。
- **PRD-LIST-006（必须）** 列表仅保留**摘要**，大对象引用存储，列表不持有 body（§16）。后端支撑：[需新建] reference-stored。

### 6.2 详情

- **PRD-DETAIL-001（必须）** 详情必须分请求/响应标签页，含 Headers、Cookies、Query、Body、Timing、TLS。后端支撑：[现成数据]。
- **PRD-DETAIL-002（必须）** Body 编辑/查看必须使用 **Monaco editor**，支持语法高亮与只读/编辑模式切换。后端支撑：前端。
- **PRD-DETAIL-003（应）** 应提供预览类型：JSON 树、图片、HTML 渲染、字体、视频/音频（按 Content-Type）。后端支撑：[需新建] 分块取流。
- **PRD-DETAIL-004（应）** 应提供请求/响应 diff（与另一会话或与重放结果比较）。后端支撑：[需新建]。
- **PRD-DETAIL-005（必须）** 必须提供 Copy as：cURL / fetch / Node / Python / Go。后端支撑：[需新建] codegen（§13）。

---

## 7. WS / TCP / UDP 流

后端支撑：[现成] `ConnWebSocket test.go:152`、`ConnTCP test.go:129`、`ConnUDP test.go:181`。

- **PRD-STREAM-001（必须）** 子消息必须**分页加载**，不一次性渲染全部帧（§16）。后端支撑：[需新建] 分页。
- **PRD-STREAM-002（必须）** 每条子消息须展示：方向、时间、大小、opcode/类型、文本/二进制、内容。后端支撑：[现成回调字段]。
- **PRD-STREAM-003（应）** 应支持流内搜索（后端索引，非前端扫描）。后端支撑：[需新建] 索引。
- **PRD-STREAM-004（应）** 应支持主动发送消息（WS/TCP/UDP）到目标连接。后端支撑：[现成] 连接对象可写（`audit:core-api`）。
- **PRD-STREAM-005（应）** 应支持对 WS/TCP/UDP 流的断点拦截改包（§8）。后端支撑：[现成回调 / 需新建断点 UI]。
- **PRD-STREAM-006（必须）** 必须提供 Hex 视图（十六进制+ASCII）用于二进制流。后端支撑：前端渲染。

---

## 8. 断点与改包

后端支撑：[现成] 回调内可读写并放行/阻断（`audit:core-api`、`test.go` 回调签名）；[需新建] 断点队列、超时策略、Mock UI。

- **PRD-BP-001（必须）** 必须支持对**请求/响应/双向**设置断点。后端支撑：[现成回调 / 需新建]。
- **PRD-BP-002（必须）** 断点操作必须含：Execute（放行）、Abort（中断）、Drop（丢弃）、Continue（继续）。后端支撑：[现成回调控制]。
- **PRD-BP-003（必须）** 命中断点时必须可编辑：URL、方法、Headers、Cookies、Body、状态码。后端支撑：[现成回调写]。
- **PRD-BP-004（应）** 应支持直接 Mock 响应（不发往上游）。后端支撑：[现成回调短路]。
- **PRD-BP-005（应）** 应支持 reset/timeout 模拟（断开/超时）。后端支撑：[现成] 弱网/超时（§10）。
- **PRD-BP-006（必须）** 必须提供**断点队列**视图，多个命中按序处理，支持超时自动放行策略（可配超时与默认动作）。后端支撑：[需新建] 队列+超时。

---

## 9. 重放与 Composer

后端支撑：[现成] 请求构造/发送基础（`audit:core-api`、`audit:script-automation-export`）；[需新建] 编排、变量、集合、导入导出。

- **PRD-RP-001（必须）** 必须支持单条重放与「发送到 Composer」。后端支撑：[现成发送 / 需新建]。
- **PRD-RP-002（应）** 应支持批量/并发重放、带断点重放。后端支撑：[需新建] 并发编排。
- **PRD-RP-003（应）** Composer 应支持变量（环境/全局/提取链）。后端支撑：[需新建]。
- **PRD-RP-004（应）** Composer 应支持 REST / SOAP / GraphQL / gRPC / WS 构造。后端支撑：[现成传输 / 需新建模板]。
- **PRD-RP-005（应）** 应支持请求集合（Collections）组织与运行。后端支撑：[需新建]。
- **PRD-RP-006（必须）** 必须支持 Postman / HAR / cURL 的导入导出。后端支撑：[需新建] 转换器。

---

## 10. 规则系统

后端支撑：[现成] 证书规则 `HTTPCertRules`、透传规则 `SetMustTcpRegexp`、规则编码（utf8/gbk/base64/hex 见 §4/§5 关联）、回调改包；[需新建] 规则分组/优先级/命中计数/日志、JSON-patch、host map、map local/remote、CORS、弱网编排上层。

### 10.1 规则管理

- **PRD-RULE-001（必须）** 规则必须支持分组、启用/禁用、优先级排序、命中计数、命中日志。后端支撑：[需新建] 规则引擎。
- **PRD-RULE-002（必须）** 规则引擎执行必须在 Go 后端完成（JS 仅编辑/展示）。后端支撑：[需新建]（遵架构铁律）。

### 10.2 匹配条件

- **PRD-RULE-003（必须）** 必须支持按 **URL/host/path/query/method/header/cookie/body/类型/状态码/进程/PID/协议** 匹配。后端支撑：[现成元数据 / 需新建匹配器]。
- **PRD-RULE-004（必须）** 匹配方式必须支持 string / wildcard / regex，并支持 **utf8/gbk/base64/hex** 编码匹配。后端支撑：[现成编码能力 / 需新建匹配器]。

### 10.3 动作

| 动作 | 级别 | 后端支撑 |
|---|---|---|
| Header 注入/删除/替换 | 必须 | [现成回调写 / 需新建动作封装] |
| Body 替换 | 必须 | [现成回调写] |
| JSON-patch | 应 | [现成] `sjson go.mod:20` + [需新建] |
| 状态码重写 | 必须 | [现成回调写] |
| Host 映射 | 必须 | [需新建] |
| Map Local（本地文件） | 必须 | [需新建] |
| Map Remote（远端重定向） | 必须 | [现成路由 / 需新建] |
| Block / Allow | 必须 | [现成回调短路] |
| No-cache | 应 | [需新建] header 改写 |
| CORS 修复 | 应 | [需新建] |
| 限速/弱网（延迟/丢包/断开/超时/带宽） | 应 | [需新建] 流控（基于回调可控发送） |

- **PRD-RULE-005（必须）** 必须实现上表标「必须」动作。后端支撑：见表。
- **PRD-RULE-006（应）** 弱网模拟应支持延迟、丢包率、主动断开、超时、带宽上限，按规则匹配生效。后端支撑：[需新建]。

---

## 11. 代理与路由

后端支撑：[现成] 上游代理（`audit:drivers-proxy-net`）、`MustTcp/SetMustTcpRegexp SunnyNet.go:2044/1998`、DNS、出口选择基础。

- **PRD-PROXY-001（必须）** 必须支持上游代理 http/https/socks5（含认证）。后端支撑：[现成] `audit:drivers-proxy-net`。
- **PRD-PROXY-002（应）** 应支持按域名/进程/协议选择上游或直连。后端支撑：[现成路由 / 需新建 UI]。
- **PRD-PROXY-003（必须）** 必须支持路由动作：direct / proxy / block / redirect。后端支撑：[现成]。
- **PRD-PROXY-004（应）** 应支持出口 IP / 网卡（NIC）选择。后端支撑：[现成] 出口绑定（`audit:drivers-proxy-net`）。
- **PRD-PROXY-005（应）** DNS 应支持本地/远端/DoH 解析选择。后端支撑：[现成本地/远端 / 需新建 DoH]。
- **PRD-PROXY-006（必须）** 必须支持 MustTcp 透传规则配置（全局与正则）。后端支撑：[现成] `SetMustTcpRegexp`（注意已全局 MustTcp 时正则无效 `Api/SunnyNet.go:1330`，UI 须提示）。

---

## 12. 文件格式

后端支撑：[现成] `.sy4` 原生格式（SunnyNet 存储）、解压解码栈；[需新建] HAR/SAZ/PCAP 转换、.bin 导出、拖拽导入。

| 格式 | 方向 | 级别 | 后端支撑 | 限制 |
|---|---|---|---|---|
| `.sy4` | 导入/导出 | 必须 | [现成] SunnyNet 原生 | 保留为主格式 |
| HAR | 导入/导出 | 必须 | [需新建] | HTTP 语义为主 |
| SAZ | 导入/导出 | 应（尽力） | [需新建] | best-effort，须声明无法完整还原 Fiddler 私有元数据 |
| PCAP/PCAPNG | 导出（元数据） | 应 | [现成] `gopacket go.mod:12` + [需新建] | **仅 L3/L4 元数据级**，应用层解密后内容不等同链路抓包，须声明限制 |
| WS/TCP/UDP `.bin` | 导出 | 应 | [需新建] | 原始字节 |

- **PRD-FILE-001（必须）** 必须保留 `.sy4` 作为主存档格式（导入/导出）。后端支撑：[现成]。
- **PRD-FILE-002（必须）** 必须支持 HAR 导入/导出。后端支撑：[需新建]。
- **PRD-FILE-003（应）** SAZ 导入/导出为 best-effort，UI 必须**声明限制**。后端支撑：[需新建]。
- **PRD-FILE-004（应）** PCAP/PCAPNG 导出仅含 L3/L4 元数据，UI 必须**声明 L3/L4 限制**。后端支撑：[现成 gopacket / 需新建]。
- **PRD-FILE-005（应）** WS/TCP/UDP 流可导出 `.bin`。后端支撑：[需新建]。
- **PRD-FILE-006（应）** 必须支持拖拽导入（.sy4/HAR/SAZ）。后端支撑：[需新建]。

---

## 13. 工具箱

后端支撑：[现成] 加解密原语 `src/RSA/RSA.go`、`circl go.mod:38`、`gopkcs12 go.mod:31`；哈希 `golang.org/x/crypto go.mod:22`；其余编解码/格式化/codegen 多为 [需新建]。

- **PRD-TOOL-001（必须）** 必须提供 Composer（§9 联动）。
- **PRD-TOOL-002（必须）** 必须提供编解码器：base64/url/hex/charset。后端支撑：[需新建/现成 charset]。
- **PRD-TOOL-003（应）** 应提供对称/非对称加解密：AES/DES/3DES/RC4/RSA/SM2。后端支撑：[现成 RSA `src/RSA/RSA.go` / 需新建其余封装]。
- **PRD-TOOL-004（应）** 应提供哈希：MD5/SHA 系列/HMAC。后端支撑：[现成] `golang.org/x/crypto`。
- **PRD-TOOL-005（应）** 应提供 JWT 解析/校验、Cookie 编辑器、URL 解析器、格式化器、文本 diff、证书查看器。后端支撑：[需新建 / 现成证书 `GetCommonName`]。
- **PRD-TOOL-006（必须）** 必须提供 codegen：cURL/Go/Python/Node/C#/Java/Swift/Kotlin。后端支撑：[需新建]。
- **PRD-TOOL-007（可）** 可集成外部工具（自定义命令对选中会话操作）。后端支撑：[需新建]。
- **PRD-TOOL-008（必须）** 工具箱处理用户密钥/凭据时必须遵守敏感数据规则（§15，`→ SEC-BOUNDARY`）。

---

## 14. 自动化

后端支撑：[现成] 脚本/导出基础（`audit:script-automation-export`）；[需新建] MCP bridge、REST API、SSE/WS 事件流、CLI。

- **PRD-AUTO-001（应）** 应提供 MCP bridge，暴露查询/导出/重放/规则等能力给 AI 客户端。后端支撑：[需新建]。
- **PRD-AUTO-002（应）** 应提供本地 REST API（启动/停止/导出/搜索/重放/规则）。后端支撑：[需新建]。
- **PRD-AUTO-003（应）** 应提供 SSE/WS 事件流（新会话/断点/状态）。后端支撑：[需新建]，须背压（§16）。
- **PRD-AUTO-004（应）** 应提供 CLI：start/stop/export/search/replay/rules。后端支撑：[需新建]。
- **PRD-AUTO-005（必须）** REST/MCP/CLI 服务默认仅绑定 `127.0.0.1`；**远程访问默认关闭**，开启须 token 认证 + 显式风险警告。后端支撑：[需新建]。`→ SEC-BOUNDARY`。
- **PRD-AUTO-006（必须）** 自动化接口必须遵守与 UI 相同的合规与脱敏约束（不提供绕过能力）。后端支撑：[需新建]。`→ SEC-BOUNDARY`。

---

## 15. 安全与隐私

> 本章为合规核心，全部 `→ SEC-BOUNDARY`。

- **PRD-SEC-001（必须）** 必须提供敏感字段自动遮罩（Authorization、Cookie、Set-Cookie、token、password、密钥等），列表/详情默认遮罩可临时显示。后端支撑：[需新建]。
- **PRD-SEC-002（必须）** 导出（HAR/SAZ/.sy4/PCAP）必须提供脱敏选项，移除/打码敏感字段。后端支撑：[需新建]。
- **PRD-SEC-003（应）** 应提供本地存储加密选项（会话库与索引）。后端支撑：[需新建]（存储层加密）。
- **PRD-SEC-004（必须）** CA 私钥必须安全存储（受 OS 凭据库/加密文件保护），不得明文落盘于公共目录。后端支撑：[现成 P12 导出 / 需新建安全存储]。
- **PRD-SEC-005（必须）** 必须提供一键还原证书/系统代理（卸载引导 + 关闭系统代理）。后端支撑：[现成] `gosysproxy`（关）/ [需新建] 证书卸载引导。
- **PRD-SEC-006（必须）** 进程崩溃时必须自动取消系统代理，避免断网。后端支撑：[需新建] 崩溃钩子 + `gosysproxy`。
- **PRD-SEC-007（必须）** 退出时若系统代理/驱动仍开启必须提示确认并提供一键还原。后端支撑：[需新建]。
- **PRD-SEC-008（必须）** 必须在主界面常驻**抓包/解密状态指示器**（是否抓包、是否解密、解密域名数）。后端支撑：[需新建]。
- **PRD-SEC-009（必须）** 首次运行必须展示法律边界声明，未确认不得开始抓包。后端支撑：[需新建]。
- **PRD-SEC-010（必须）** 严禁实现任何凭据窃取、隐蔽 CA 安装、证书固定绕过、规避 OS 安全提示的功能；相关请求一律拒绝并展示合规说明。后端支撑：N/A（设计约束）。

---

## 16. 性能需求（NFR）

> 铁律：不向前端传全量数据；虚拟滚动 + 后端分页；大体惰性/分块；WS/TCP/UDP 子消息分页；后端搜索索引；事件背压；抓包核心即便 UI 卡死也不丢包；批量 UI 刷新 100–500ms。

- **PRD-NFR-001（必须）** 10 万会话列表滚动必须流畅（虚拟滚动，帧率不显著下降）。后端支撑：[需新建] 分页+虚拟滚动。
- **PRD-NFR-002（必须）** 100 万会话必须可经后端搜索索引检索且不 OOM。后端支撑：[需新建] 索引。
- **PRD-NFR-003（必须）** 1GB 响应体绝不整体载入前端，必须分块/惰性获取。后端支撑：[需新建] 分块接口。
- **PRD-NFR-004（必须）** 抓包核心必须不丢包，即使前端冻结；采用事件队列 + 背压。后端支撑：[需新建] 背压队列（核心捕获在 SunnyNet）。
- **PRD-NFR-005（必须）** UI 批量刷新间隔必须为 100–500ms（合并事件）。后端支撑：[需新建]。
- **PRD-NFR-006（必须）** 搜索必须使用后端索引，禁止前端全量扫描。后端支撑：[需新建]。
- **PRD-NFR-007（必须）** 大对象必须引用存储，列表仅保留摘要。后端支撑：[需新建]。
- **PRD-NFR-008（必须）** 必须设置内存上限并在超限时自动溢写磁盘（auto-spill）。后端支撑：[需新建]。
- **PRD-NFR-009（必须）** WS/TCP/UDP 子消息必须分页，不一次性传输。后端支撑：[需新建]。
- **PRD-NFR-010（应）** 存储引擎须在 SQLite / Badger / Bolt 中择一并书面论证；搜索索引须在 Bleve / SQLite-FTS / 自建倒排中择一并书面论证。后端支撑：[需新建]（注：仓库已含 `go-redis go.mod:10` 可选缓存层）。

> 存储/索引选型论证须作为架构文档（`docs/ARCHITECTURE.md`，[需新建]）的一部分；本 PRD 仅约束「必须论证」。

---

## 17. 工程质量需求

- **PRD-QA-001（必须）** 前端 TypeScript 必须开启 strict 模式。
- **PRD-QA-002（必须）** Go 测试必须可用 `-race` 运行（`go test -race ./...`）。
- **PRD-QA-003（必须）** 规则引擎、解码器、导入导出（HAR/SAZ/PCAP/cURL/Postman）必须有单元测试。
- **PRD-QA-004（应）** 前端关键组件必须有组件测试（列表虚拟滚动、详情、断点、规则编辑）。
- **PRD-QA-005（应）** 必须有 E2E 用例覆盖：启动抓包→产生会话→详情查看→断点改包→重放→导出 HAR→规则命中→系统代理还原。
- **PRD-QA-006（必须）** CI 必须运行：Go 构建（`CGO_ENABLED=1` + 平台工具链，见 `audit:build-deps-integration`）、`go test -race`、前端 lint/typecheck/test、产物打包冒烟。
- **PRD-QA-007（必须）** 必须锁定 Go 版本以兼容 Win7（≤ Go 1.20.x，`go.mod:3`、`README.md:122`）；升级须评估 Win7 取舍。
- **PRD-QA-008（应）** 驱动二进制（`WinDivert*.sys`/`netfilter2.sys`/`nfapi.dll`）分发须随包并处理签名，CI 须校验存在性（`src/Resource/`）。

---

## 附录 A：后端能力速查（现成 vs 需新建）

| 能力 | 状态 | 关键引用 |
|---|---|---|
| HTTP/TCP/WS/UDP 回调 | 现成 | `test.go:102/129/152/181/207` |
| HTTP/2 指纹 | 现成 | `src/public/h2Config.go:6-13` |
| CA 生成/导出 | 现成 | `CertificateManager.go:401/483/488/493/523` |
| 按域名解密 + mTLS | 现成 | `SunnyNet/CertManager.go:26/10-17`、`CertificateManager.go:128/290` |
| MustTcp 透传 | 现成 | `SunnyNet.go:2044/1998` |
| 出站 TLS/JA3 指纹 | 现成 | `RandomTLS.go:8`、`tlsClient/ja3.go:17` |
| 驱动（NFAPI/Proxifier/Tun/WinDivert） | 现成 | `test.go:65`、`src/Resource/` |
| 系统代理 | 现成 | `Trisia/gosysproxy go.mod:6` |
| 进程信息 | 现成 | `shirou/gopsutil go.mod:15` |
| 解压（gzip/br/zstd） | 现成 | `klauspost/compress go.mod:14`、`brotli go.mod:7` |
| protobuf | 现成（raw）/需新建（schema/猜测） | `protobuf go.mod:30` |
| 握手信息 surface（JA3S/版本/cipher/链/SAN/expiry） | 需新建 | 数据在 `ClientHelloMsg`/`u_fingerprinter.go:36`，主回调零透出 |
| SSLKEYLOGFILE/keylog | 需新建（底层就绪） | `src/crypto/tls/common.go:845` |
| pinning 失败→建议透传 | 需新建（识别现成） | `SunnyNet.go:1195/1243` |
| 整机一致指纹编排 | 需新建 | cipher 与 H2 帧独立未联动 |
| 规则引擎（分组/优先级/动作/弱网） | 需新建 | — |
| 会话索引/分页/溢写 | 需新建 | — |
| HAR/SAZ/PCAP 转换 | 需新建 | `gopacket go.mod:12` |
| MCP/REST/SSE/CLI 自动化 | 需新建 | — |
| HTTP/3/QUIC 拦截 | 就绪/预留 | `quic-go-utls go.mod:36` |

## 附录 B：合规交叉引用索引（→ SEC-BOUNDARY）

`docs/SECURITY_BOUNDARIES.md`（**需新建，P0**）须覆盖：CA 安装授权（PRD-DEC-003）、keylog 导出（PRD-DEC-008）、不可解密诊断而非绕过（PRD-DEC-011）、驱动提权风险（PRD-CAP-003）、禁止静默抓包（PRD-CAP-007）、远程自动化 token（PRD-AUTO-005/006）、敏感字段遮罩与脱敏（PRD-SEC-001/002）、CA 私钥存储（PRD-SEC-004）、崩溃/退出代理还原（PRD-SEC-006/007）、首启声明（PRD-SEC-009）、禁止凭据窃取/固定绕过（PRD-SEC-010）。
