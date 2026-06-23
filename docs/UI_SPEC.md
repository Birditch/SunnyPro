# SunnyPro Debugger — UI/UX 设计规范 (UI_SPEC)

> 前端：**Vite + React + TypeScript + MUI (Material)**（已定；按 Next.js 的目录/路由/状态结构抽象组织）；桌面壳：**Wails**。
> JS 层职责：**仅展示与交互**。所有抓包/解密/规则/重放/驱动/证书/代理/存储/索引由 Go 后端 (SunnyNet) 完成。
> 本文档所有会话字段均映射到审计确认的 SunnyNet 回调对象方法（如 `httpConn.URL()` / `Method()` / `PID()` / `GetProcessName()` / `LocalAddress()` / `ServerAddress()` / `Type()` / `MessageId()`，见 `SunnyNet/ConnHTTP.go`）。标注「需新建」的能力表示 SunnyNet 当前未暴露、需在后端补齐。

---

## 目录

- [1. 设计语言](#1-设计语言)
  - [1.1 视觉基调](#11-视觉基调)
  - [1.2 主题：暗/亮/跟随系统](#12-主题暗亮跟随系统)
  - [1.3 密度：紧凑/舒适](#13-密度紧凑舒适)
  - [1.4 可调面板与布局切换](#14-可调面板与布局切换)
  - [1.5 设计令牌 (Design Tokens)](#15-设计令牌-design-tokens)
- [2. 主界面布局](#2-主界面布局)
  - [2.1 整体线框图](#21-整体线框图)
  - [2.2 顶部工具栏](#22-顶部工具栏)
  - [2.3 左侧导航栏 (Left Rail)](#23-左侧导航栏-left-rail)
  - [2.4 中央会话表格](#24-中央会话表格)
  - [2.5 右/下详情面板](#25-右下详情面板)
  - [2.6 底部状态栏](#26-底部状态栏)
- [3. 会话表格](#3-会话表格)
  - [3.1 列定义](#31-列定义)
  - [3.2 列交互](#32-列交互)
  - [3.3 虚拟滚动与增量更新](#33-虚拟滚动与增量更新)
  - [3.4 颜色规则](#34-颜色规则)
- [4. 详情面板](#4-详情面板)
  - [4.1 请求标签页](#41-请求标签页)
  - [4.2 响应标签页](#42-响应标签页)
  - [4.3 Monaco 编辑器与大 Body 分块](#43-monaco-编辑器与大-body-分块)
  - [4.4 预览类型](#44-预览类型)
  - [4.5 Diff 与 Copy as](#45-diff-与-copy-as)
- [5. WS/TCP/UDP 流视图](#5-wstcpudp-流视图)
- [6. 断点面板](#6-断点面板)
- [7. Composer / 重放](#7-composer--重放)
- [8. 规则编辑器](#8-规则编辑器)
- [9. 命令面板 (Ctrl/Cmd+K)](#9-命令面板-ctrlcmdk)
- [10. 过滤语法栏 (DSL)](#10-过滤语法栏-dsl)
- [11. 设置中心](#11-设置中心)
- [12. 新手引导](#12-新手引导)
- [13. 错误体验](#13-错误体验)
- [14. 性能相关 UI 约定](#14-性能相关-ui-约定)
- [15. 组件清单与状态管理建议](#15-组件清单与状态管理建议)

---

## 1. 设计语言

### 1.1 视觉基调

专业开发者工具风格 (professional devtools)，对标 Charles / Proxyman / HTTP Toolkit，但更现代：

- **信息密度优先**：默认紧凑表格、单行行高、等宽数字列，避免过度留白。
- **冷静中性色板**：灰阶为主，语义色（成功/警告/错误/信息）仅用于状态徽标、行着色、徽章；不滥用品牌强调色。
- **结构清晰**：三区固定（导航 / 列表 / 详情），分隔线 1px，区块标题用 12px 大写字母间距 (overline)。
- **等宽字体**：所有 URL、Header、Hex、Body、Raw 区域使用 `ui-monospace` / `JetBrains Mono` / `Cascadia Code`。界面文字使用系统 UI 字体栈。
- **零模态阻塞**：长任务用进度条 + 非阻塞 Snackbar；破坏性操作用确认对话框（遵循全局安全规则）。

### 1.2 主题：暗/亮/跟随系统

- 三态切换：`dark` / `light` / `system`（默认 `system`）。
- 通过 MUI `createTheme` + `ThemeProvider`，配合 `useMediaQuery('(prefers-color-scheme: dark)')` 实现 `system`。
- 主题持久化在后端配置（Wails `Settings.Get/Set`），而非仅 localStorage，保证桌面重启一致。
- Monaco 编辑器主题与全局主题联动（`vs-dark` / `vs`）。
- 切换无闪烁：使用 MUI `CssVarsProvider` + `getInitColorSchemeScript`（首屏注入，避免主题闪烁；Vite 入口 `index.html` 注入）。

### 1.3 密度：紧凑/舒适

| 密度 | 表格行高 | 控件尺寸 | 适用 |
|---|---|---|---|
| `compact` | 24px | MUI `size="small"` | 大量会话、宽屏 (默认) |
| `comfortable` | 32px | MUI `size="medium"` | 演示、教学、触控 |

- 通过全局 `<DensityProvider>` 注入 MUI theme overrides（`MuiTableCell`, `MuiButton`, `MuiTextField` 的 padding）。
- 密度切换即时生效，状态存后端配置。

### 1.4 可调面板与布局切换

- 所有主区块用可拖拽分隔条 (resizable splitter)，记忆每个分隔位置（百分比 + 像素 min 约束）。
- **布局切换**：详情面板可在 **右侧 (left-right)** 与 **底部 (top-bottom)** 之间切换。
  - `left-right`：会话表格在左，详情在右（宽屏推荐）。
  - `top-bottom`：会话表格在上，详情在下（竖屏 / 超宽 URL 推荐）。
- 左侧导航栏可折叠为图标条 (rail collapse)。
- 详情面板可全屏 (maximize) 或弹出为独立窗口（Wails 多窗口，需新建多窗口路由）。
- 布局预设：`Capture`（默认）/ `Compose`（重放为主）/ `Inspect`（详情最大化）/ `Rules`。

### 1.5 设计令牌 (Design Tokens)

```ts
// theme/tokens.ts
export const tokens = {
  spacing: 8,                 // MUI base spacing unit
  radius: { sm: 4, md: 8, lg: 12 },
  font: {
    ui: 'Inter, system-ui, "Segoe UI", Roboto, sans-serif',
    mono: 'ui-monospace, "JetBrains Mono", "Cascadia Code", Menlo, monospace',
  },
  semantic: {
    success: '#2e7d32', warning: '#ed6c02',
    error:   '#d32f2f', info:    '#0288d1',
    method:  { GET:'#2e7d32', POST:'#0288d1', PUT:'#ed6c02', DELETE:'#d32f2f', PATCH:'#7b1fa2' },
    status:  { '2xx':'#2e7d32', '3xx':'#0288d1', '4xx':'#ed6c02', '5xx':'#d32f2f' },
  },
  density: { compact: 24, comfortable: 32 },
};
```

---

## 2. 主界面布局

### 2.1 整体线框图

```
┌──────────────────────────────────────────────────────────────────────────────────────────────┐
│ ▶Start ⏹Stop │ 🗑Clear  💾Save  ⬇Import  ⬆Export │ 🔍[Filter DSL ............] │ ⚙ ▾Layout  ?  │  ← TopToolbar
│ 🌐SysProxy:ON  🔒HTTPS:ON(82域)  📜CA:Trusted  🧩Driver:NFAPI  🤖MCP:●  🎯Scope:Chrome          │  ← StatusChips row
├───────────────┬──────────────────────────────────────────────────────┬───────────────────────┤
│  LEFT RAIL    │  CENTER · Session Table (virtualized)                  │  DETAIL (right)        │
│ ───────────── │ ──────────────────────────────────────────────────── │ ───────────────────── │
│ ▾ Hosts       │ # │Time │Dur │M  │St │Proto│Host        │Path     │Sz│ │ [Request][Response]   │
│   ▾api.x.com  │ 1 │09:01│ 42 │GET│200│h2   │api.x.com   │/login   │1k│ │ ┌───────────────────┐ │
│     /login    │ 2 │09:01│120 │POST│401│h2  │api.x.com   │/token   │2k│ │ │Overview Headers   │ │
│     /token    │ 3 │09:02│ 18 │GET│200│h1.1│cdn.x.com   │/a.js    │30k││ │ │Cookies Query Body │ │
│   ▸cdn.x.com  │ 4 │09:02│ -- │GET│ -- │ws  │ws.x.com    │/live    │--│ │ │Raw Hex Preview    │ │
│ ───────────── │ 5 │09:03│890 │GET│500│h2  │api.x.com   │/users   │ 5k││ │ │TLS Timing Process │ │
│ ▾ Processes   │ ◀── color rows by rule; pinned breakpoint rows glow ──▶│ ├───────────────────┤ │
│   chrome 1234 │ ...                                                    │ │ (Monaco / preview │ │
│   node   9981 │ ...                                  [virtual window]  │ │  / hex / timing)  │ │
│ ───────────── │ ...                                                    │ │                   │ │
│ ▾ Rule Groups │ ...                                                    │ └───────────────────┘ │
│   ☑ Auth Mock │ ...                                                    │                       │
│   ☐ Mobile UA │ ...                                                    │  ‖ resizable splitter │
│ ───────────── │ ...                                                    │                       │
│ ★ Favorites   │ ...                                                    │                       │
├───────────────┴──────────────────────────────────────────────────────┴───────────────────────┤
│ Port:2025 │ Proxy:System │ Sessions:12,438 │ Mem:412MB │ CPU:7% │ Drop:0 Err:3 │ Hits:21 │ 🛡Admin │  ← StatusBar
└──────────────────────────────────────────────────────────────────────────────────────────────┘
```

> 布局切换为 `top-bottom` 时，CENTER 与 DETAIL 上下排列，水平分隔条移动到表格与详情之间。

### 2.2 顶部工具栏

单行 MUI `AppBar` + 第二行状态徽标 (`Chip` 组)。

**操作区（左）**
| 控件 | 说明 | 后端绑定 |
|---|---|---|
| ▶ Start / ⏹ Stop | 启动/停止监听 | `Sunny.Start()` / `Close()` |
| 🗑 Clear | 清空当前会话视图（仅清前端 + 释放后端引用） | 后端清表+释放 body 引用 |
| 💾 Save | 保存会话集（`.sunny` / HAR） | 后端导出（需新建 HAR 导出器） |
| ⬇ Import | 导入会话 / HAR / pcap | 后端解析 |
| ⬆ Export | 导出选中（HAR/curl/原始/CSV） | 后端导出 |

**搜索/过滤区（中）**
- 🔍 过滤 DSL 输入框（见 §10），带语法高亮、自动补全、保存的过滤器下拉。
- 区分「实时过滤 (filter)」与「全量搜索 (search via backend index)」两个入口。

**状态徽标区（右 / 第二行）**
| 徽标 | 状态值 | 含义 |
|---|---|---|
| 🌐 SysProxy | ON / OFF / Partial | 系统代理（`Trisia/gosysproxy`） |
| 🔒 HTTPS | ON(n域) / OFF | 解密开启域名数（`AddHttpCertificate` 注册数） |
| 📜 CA | Trusted / NotTrusted / NotInstalled | 根证书信任状态（需新建信任探测） |
| 🧩 Driver | None / Proxifier / NFAPI / Tun | 驱动模式（`OpenDrive(0/1/2)`） |
| 🤖 MCP | ●连接 / ○断开 / 关闭 | 自动化 MCP 服务状态（需新建） |
| 🎯 Scope | All / 进程名 / 域名集 | 抓取范围 |

点击徽标 → 跳到对应设置页或弹出快捷操作 (Popover)。

### 2.3 左侧导航栏 (Left Rail)

可折叠，含 4 个分组（MUI `TreeView` + `List`）：

1. **Hosts 树**：按 Host → Path 层级聚合（数据来自 `ServerAddress()` / `URL()`），节点显示计数徽标。点击过滤当前列表。
2. **进程列表**：按 `GetProcessName()` + `PID()` 分组，显示进程图标、会话数；右键「仅抓此进程 / 排除」。
3. **规则分组 (Rule Groups)**：复选框启停规则组，命中数徽标；双击进规则编辑器 (§8)。
4. **收藏 (Favorites)**：用户标星的会话 / 过滤器 / Composer 请求。

底部：「+ 新建过滤视图」按钮。

### 2.4 中央会话表格

虚拟化表格，详见 §3。顶部有迷你工具条：列设置 ⚙、自动滚动锁 🔒、分组开关、当前条数 / 已过滤条数。

### 2.5 右/下详情面板

主选项卡 `Request` / `Response`（WS/TCP/UDP 会话替换为「流视图」，见 §5），详见 §4。空状态显示骨架屏占位 + 「选择一个会话查看详情」。

### 2.6 底部状态栏

MUI 细高度 `Toolbar`，等宽数字，左→右：

```
Port:2025 │ Proxy:System │ Sessions:12,438 (filtered 320) │ Mem:412MB │ CPU:7% │ Drop:0 Err:3 │ Hits:21 │ 🛡Admin:Yes
```

| 字段 | 来源 |
|---|---|
| Port | 监听端口（`Sunny` 实例端口） |
| Proxy | System / Manual / Driver |
| Sessions | 总数 / 当前过滤数（后端计数，非前端长度） |
| Mem / CPU | 进程指标（`shirou/gopsutil`，需新建上报通道） |
| Drop / Err | 丢包数 / 错误数（背压指示，见 §14） |
| Hits | 规则命中累计 |
| Admin | 管理员权限（`winAdminRun.go`） |

---

## 3. 会话表格

### 3.1 列定义

全列默认顺序（可拖拽重排/隐藏/固定）。「来源」列标注后端方法，`需新建` 表示 SunnyNet 当前未透出。

| 列 | 标题 | 宽 | 对齐 | 来源 / 说明 |
|---|---|---|---|---|
| 序号 | # | 56 | 右 | `MessageId()` / 前端递增序 |
| 时间 | Time | 88 | 右 | 请求开始时间（需新建时间戳上报） |
| 耗时 | Dur | 64 | 右 | ms（请求→响应完成，需新建 timing 上报） |
| 方法 | M | 56 | 中 | `Method()` |
| 状态 | St | 56 | 右 | `GetResponseCode()` |
| 协议 | Proto | 64 | 中 | `Proto()` / `GetResponseProto()`（h1.1/h2/ws/tcp/udp） |
| Host | Host | 200 | 左 | `ServerAddress()` |
| Path | Path | 280 | 左 | `URL()` path 段 |
| Query | Query | 200 | 左 | `URL()` query 段 |
| 类型 | Type | 80 | 中 | Content-Type 简写 (json/html/img/js/css…) |
| 请求大小 | Req | 72 | 右 | `len(GetRequestBody())` |
| 响应大小 | Resp | 72 | 右 | `len(GetResponseBody())` / 引用大小 |
| 进程 | Proc | 120 | 左 | `GetProcessName()` |
| PID | PID | 64 | 右 | `PID()` |
| 本地 | Local | 130 | 左 | `LocalAddress()` / `ClientIP()` |
| 远端 | Remote | 130 | 左 | `ServerAddress()` 解析 IP |
| 端口 | Port | 56 | 右 | 远端端口 |
| TLS | TLS | 72 | 中 | h2/TLS1.3 等（部分需新建，见审计 §3） |
| 规则命中 | Rule | 90 | 左 | 命中规则名/数 |
| 断点 | BP | 40 | 中 | `SetBreak()` 断点状态标记 |
| 备注 | Note | 160 | 左 | `GetNote()` / `SetNote()` |
| 颜色 | ● | 32 | 中 | 颜色规则结果（见 §3.4） |
| 收藏 | ★ | 32 | 中 | 前端标星 |
| 错误 | Err | 120 | 左 | `Error()` |

默认显示：`# Time Dur M St Proto Host Path Type Req Resp Proc`，其余默认隐藏，可在列设置开启。

### 3.2 列交互

- **拖拽重排**：表头 drag-reorder。
- **隐藏/显示**：列设置菜单 (checkbox list) 或表头右键。
- **固定 (pin)**：序号/方法/状态可固定到左侧（sticky column）。
- **列宽记忆**：每列宽度、顺序、可见性、固定状态持久化到后端配置（按布局预设分别保存）。
- **排序**：点击表头排序（后端排序大数据集，前端不全量排）。
- **右键行菜单**：复制为 (curl/HAR/raw)、重放到 Composer、加断点、加规则、标星、加备注、仅显示此 Host/进程、删除。

### 3.3 虚拟滚动与增量更新

```
┌ Session Table (react-virtuoso / TanStack Virtual) ─────────────┐
│  visible window = viewport rows + overscan(20)                  │
│  total rows known from backend count (NOT array length)        │
│  row data fetched by backend pagination: getRows(offset,limit) │
│  new events → ring buffer → batched flush every 100–500ms      │
│  autoscroll lock: follow tail unless user scrolls up           │
└────────────────────────────────────────────────────────────────┘
```

- 仅渲染可视窗口行；100k 会话流畅滚动。
- 行数据为「摘要 (summary)」，大 body 引用存储，列表绝不持有完整 body。
- 增量更新：后端推送 `session.new` / `session.update`（状态/耗时回填）事件，前端按 id 局部更新对应行，避免整表重渲。
- 1M 会话：列表只缓存窗口内 + LRU；超量后端落盘 (auto-spill)，滚动按需取页。

### 3.4 颜色规则

- 用户定义「条件 → 行颜色 / 文字色 / 加粗」规则（复用 §8 条件构建器）。
- 内置默认：5xx 红、4xx 橙、3xx 蓝、断点命中行高亮发光、被规则改写行左侧色条。
- 颜色由后端在生成行摘要时计算并附 `colorTag` 字段，前端只渲染（避免前端逐行扫描）。

```
┌────────────────────────────────────────────────┐
│ ● │  5 │ 09:03 │ 890 │GET │500│ api.x.com │/users│  ← 红底  (5xx rule)
│ ● │  2 │ 09:01 │ 120 │POST│401│ api.x.com │/token│  ← 橙字  (4xx rule)
│ ⬤ │  9 │ 09:05 │  -- │POST│ --│ api.x.com │/pay  │  ← 发光  (breakpoint)
└────────────────────────────────────────────────┘
```

---

## 4. 详情面板

### 4.1 请求标签页

`Overview | Headers | Cookies | Query | Body | Raw | Hex | Preview | TLS | Timing | Process`

| 标签 | 内容 | 来源 |
|---|---|---|
| Overview | 方法/URL/协议/状态/耗时/大小/进程摘要卡片 | 多方法聚合 |
| Headers | 请求头 key-value 表（可搜索、可编辑触发重放） | `GetRequestHeader()` |
| Cookies | 解析 Cookie 头为表格 | 解析 Header |
| Query | URL query 解析表 | `URL()` |
| Body | 结构化 body（JSON 树 / 表单 / multipart 列表） | `GetRequestBody()` |
| Raw | 原始请求文本（请求行+头+体） | 组合 |
| Hex | 十六进制视图（offset / hex / ascii 三栏） | 原始字节 |
| Preview | 按类型渲染（见 §4.4） | body + content-type |
| TLS | SNI/ALPN/版本/cipher/JA3/证书链/SAN/expiry | 部分需新建（审计 §3）|
| Timing | 阶段瀑布（DNS/Connect/TLS/TTFB/Download） | 需新建 timing |
| Process | 进程名/PID/路径/命令行（若可得） | `GetProcessName()`/`PID()` |

### 4.2 响应标签页

`Overview | Headers | Cookies | Body | Raw | Hex | Preview | TLS | Timing`

- Headers/Cookies/Body/Raw/Hex/Preview 同请求，数据源 `GetResponseHeader()` / `GetResponseBody()` / `GetResponseCode()` / `GetResponseProto()`。
- 自动解压标识（gzip/deflate/br/zstd，由 `klauspost/compress` + `andybalholm/brotli` 后端解码），显示「原始压缩 / 已解压」切换。

### 4.3 Monaco 编辑器与大 Body 分块

- Body/Raw 使用 **Monaco**（JSON/HTML/XML/JS 语法高亮、折叠、查找、格式化）。
- 只读默认；进入「编辑模式」可改后重放（不改原会话）。
- **分块加载**：
  - body ≤ 256KB：一次性加载。
  - 256KB–5MB：后端分块流式 (`getBodyChunk(id, offset, len)`)，编辑器渐进填充 + 进度条。
  - > 5MB：默认仅加载首块 + 「加载更多 / 下载到文件 / 用外部工具打开」；1GB body **绝不整体进前端**。
- Hex 视图同样分块虚拟化（按 offset 取窗口）。

```
┌ Response · Body ────────────────────────────┐
│ [JSON ▾] [Pretty][Raw][Decoded] 🔍find  ⤓dl  │
│ 1  {                                         │
│ 2    "user": { "id": 42, "name": "Ann" },    │
│ 3    "token": "ey…(truncated)"               │
│ …  ░░░░░ loading chunk 3/40 (256KB each) ░░░ │
└──────────────────────────────────────────────┘
```

### 4.4 预览类型

| 类型 | 渲染 |
|---|---|
| image | `<img>` + 尺寸/格式信息，棋盘透明背景 |
| audio | `<audio>` 播放器 |
| video | `<video>` 播放器 |
| font | 字形预览（A-Z 0-9 样本，应用该字体） |
| pdf | 内嵌 PDF 查看器（分页，懒加载） |
| json | 可折叠 JSON 树 + 路径复制（`tidwall/gjson` 后端辅助） |
| html | 沙箱 iframe 渲染（禁脚本）+ DOM 源切换 |
| 其他 | 回退 Hex / 文本 |

大媒体走 blob URL + range 流，不进内存数组。

### 4.5 Diff 与 Copy as

- **Diff**：选两个会话 → Monaco diff（Headers / Body 分别对比）；或「与上次相同 URL 对比」。
- **Copy as 菜单**：`curl` / `curl (cmd)` / `PowerShell` / `fetch` / `wget` / `HAR` / `Raw` / `JSON (body)` / `Headers`。
- **Save Response Body** 到文件（后端写盘，`SaveRawRequestData` 类比）。

---

## 5. WS/TCP/UDP 流视图

WebSocket / TCP / UDP 会话的详情面板替换为「流视图」（数据来自 `ConnWebsocket.go` / `ConnTCP.go` / `ConnUDP.go`，`MessageId()` 标识子消息）。

```
┌ WebSocket Stream · ws.x.com/live ─────────────────────────────────────────┐
│ 🔍[filter ......] [▼Dir:All] [▼Type:All] ⬆Export bin  ⏸Pause  📊 Stats     │
├────┬──────────┬─────┬──────┬────────┬─────────────────────────────────────┤
│ #  │ Time     │ Dir │ Len  │ Opcode │ Preview (text / hex) · DecodeStatus  │
├────┼──────────┼─────┼──────┼────────┼─────────────────────────────────────┤
│ 1  │ 09:01.23 │  ▲  │  64  │ text   │ {"op":"sub","ch":"ticker"}   ✓json   │
│ 2  │ 09:01.41 │  ▼  │ 128  │ text   │ {"price":"42.10",...}        ✓json   │
│ 3  │ 09:01.55 │  ▼  │  12  │ ping   │ 0x09 ……                      ─       │
│ 4  │ 09:02.10 │  ▲  │ 256  │ binary │ 1f 8b 08 00 … (protobuf?)    ⚠decode │
└────┴──────────┴─────┴──────┴────────┴─────────────────────────────────────┘
┌ Selected frame ───────────────┐ ┌ Hex stream (continuous) ───────────────┐
│ [Text][Hex][Decoded(proto)]   │ │ 0000  7b 22 6f 70 22 3a 22 73  {"op":"s │
│ {"op":"sub","ch":"ticker"}    │ │ 0008  75 62 22 2c 22 63 68 22  ub","ch" │
└───────────────────────────────┘ └─────────────────────────────────────────┘
┌ Active send ──────────────────────────────────────────────────────────────┐
│ [Text▾] [................................................] [Send ▲] [Tmpl▾] │
└────────────────────────────────────────────────────────────────────────────┘
```

- **子消息表格**：方向 (▲发/▼收)、时间、长度、Opcode、文本/Hex 预览、解码状态（✓/⚠/─）。虚拟滚动（长连接百万帧）。
- **方向/类型过滤、文本搜索**：后端索引子消息。
- **导出二进制**：单帧或整流导出 `.bin`。
- **主动发送框**：向当前活动连接注入消息（text/binary/ping），需后端支持注入（WS/TCP/UDP 写通道）。
- **连续 Hex 流**：TCP/UDP 字节流以连续 hex dump 呈现，可按方向分色。
- TCP/UDP 同结构，无 Opcode 列，改为「段序号 / 数据报序号」。

---

## 6. 断点面板

当会话被断点拦截（`SetBreak(true)`，`StopRequest(...)` 等待裁决），进入断点队列。

```
┌ Breakpoints (Queue: 3) ───────────────────────────────────────────────────┐
│ ▶ #9  POST api.x.com/pay      [Request paused]   ⏱ waiting 12s             │
│   #11 GET  api.x.com/me       [Response paused]                            │
│   #14 POST api.x.com/login    [Request paused]                            │
├────────────────────────────────────────────────────────────────────────────┤
│ Editing #9 · Request                                                        │
│ [Method ▾ POST] URL: [https://api.x.com/pay .......................]        │
│ Headers ┌───────────────┬──────────────────────────┐                       │
│         │ Authorization │ Bearer ey...    [edit][x] │                       │
│         │ Content-Type  │ application/json          │                       │
│         └───────────────┴──────────────────────────┘ [+ add]               │
│ Body (Monaco) ┌──────────────────────────────────────────────────────────┐ │
│               │ {"amount": 100, "to": "acct_1"}                          │ │
│               └──────────────────────────────────────────────────────────┘ │
├────────────────────────────────────────────────────────────────────────────┤
│ [▶ Execute] [⤓ Send to server unchanged] [✖ Abort] [🗑 Drop] [⏭ Continue]  │
│ [🎭 Mock response…]                                                          │
└────────────────────────────────────────────────────────────────────────────┘
```

| 按钮 | 行为 | 后端 |
|---|---|---|
| Execute | 应用编辑后放行 | 写回 `SetRequestBody`/`SetRequestHeader`/`UpdateURL` 后继续 |
| Abort | 中断该请求（不发往上游） | 关闭连接 |
| Drop | 丢弃并返回空/连接重置 | 终止 |
| Continue | 原样放行 | 不修改继续 |
| Mock | 直接返回自定义响应（不打上游） | `StopRequest(StatusCode, Data, Header)` |

- 支持「在请求时断 / 在响应时断 / 两者」开关（基于条件，复用 §8 条件构建器）。
- 队列可逐个或批量处理；超时策略可配置（自动放行 / 保持）。

---

## 7. Composer / 重放

```
┌ Composer ─────────────────────────────────────────────────────────────────┐
│ Collections ▾ │ [REST] [SOAP] [GraphQL] [gRPC] [WebSocket]                  │
│ ▾ My APIs     │ ┌─ Request ────────────────────────────────────────────┐   │
│   • login     │ │ [POST ▾] [https://{{base}}/login ..............] [Send]│   │
│   • pay       │ │ Params│Headers│Auth│Body│Pre-script│Tests             │   │
│ ▾ Env: Staging│ │ Body: [JSON▾] {"user":"{{u}}","pwd":"{{p}}"}          │   │
│   {{base}}=…  │ └────────────────────────────────────────────────────────┘   │
│   {{u}}=…     │ ┌─ Response ───────────────────────────────────────────┐   │
│               │ │ 200 OK · 42ms · 1.2KB  [Body][Headers][Cookies][Raw] │   │
│               │ └────────────────────────────────────────────────────────┘   │
└───────────────┴──────────────────────────────────────────────────────────────┘
```

- **协议模式**：
  - REST：方法/URL/Params/Headers/Auth/Body。
  - SOAP：XML 模板 + WSDL 操作选择（需新建 WSDL 辅助）。
  - GraphQL：query/mutation 编辑器 + variables + schema introspection。
  - gRPC：proto 导入 + 方法选择 + 消息表单（`google.golang.org/protobuf`）。
  - WebSocket：连接 + 消息序列脚本 + 实时帧表。
- **集合 (Collections)**：树形组织请求，导入/导出（Postman/HAR/OpenAPI 兼容，需新建转换器）。
- **变量 (Variables)**：环境变量 `{{var}}`、全局/集合/环境三级作用域、运行时提取（从响应写变量）。
- **从会话重放**：右键会话「Send to Composer」预填充。
- **Pre-script / Tests**：轻量 JS（沙箱，仅请求构造与断言，不触碰核心抓包）。
- 所有实际发送由后端执行（指纹/代理/证书一致），前端仅编辑与展示。

---

## 8. 规则编辑器

```
┌ Rules ─────────────────────────────────────────────────────────────────────┐
│ Groups ▾            │ Rule: "Mock auth 401→200"                  [Enabled ☑] │
│ ▾ ☑ Auth Mock       │ ┌ When (ALL ▾ of) ──────────────────────────────────┐ │
│   • Mock auth …     │ │ [host  ▾][equals    ▾][api.x.com         ] (match▾)│ │
│   • Strip token     │ │ [path  ▾][matches   ▾][^/token$          ] (regex) │ │
│ ▾ ☐ Mobile UA       │ │ [status▾][>=        ▾][400               ]         │ │
│   • iOS UA          │ │ [+ condition]                                      │ │
│ ▾ ☐ Map Local       │ └────────────────────────────────────────────────────┘ │
│   • /a.js → file    │ ┌ Then (do) ────────────────────────────────────────┐ │
│ [+ Group] [+ Rule]  │ │ • Set response status [200]                        │ │
│                     │ │ • Set response body   [{...}]  / from [file…]      │ │
│                     │ │ • Add/Set/Remove header […]                        │ │
│                     │ │ • Map local  [pick file/folder…]                   │ │
│                     │ │ • Map remote [https://staging…]                    │ │
│                     │ │ • Set breakpoint / color / tag / redirect / delay │ │
│                     │ │ [+ action]                                         │ │
│                     │ └────────────────────────────────────────────────────┘ │
│                     │ [Save] [Test against selected session] [Duplicate]     │
├─────────────────────┴────────────────────────────────────────────────────────┤
│ Hit Log: 09:03 #5 matched "Mock auth" → status 200  | 09:05 #9 matched …      │
└────────────────────────────────────────────────────────────────────────────┘
```

- **组树**：组可启停、排序、优先级；规则继承组开关。
- **条件构建器**：`field ▾ | op ▾ | value | match-type`。
  - field：method/url/host/path/query/header/status/proto/type/process/pid/size/tls/tag…
  - op：equals / not / contains / matches(regex) / >= / <= / in / exists。
  - match-type：plain / regex / glob / case-insensitive。
  - 逻辑组合：ALL / ANY / 嵌套组。
- **动作构建器**：改请求/响应头体、状态、重定向、延迟、Map Local（文件/目录选择器）、Map Remote（URL 选择器，`UpdateURL`/`SetAgent`）、设断点、着色、打标签。
- **Map Local/Remote 选择器**：原生文件/文件夹对话框（Wails）+ URL 输入与校验。
- **命中日志**：实时显示规则命中（id/规则名/动作），可点击跳到对应会话。
- **测试**：对选中会话试运行规则，预览 before/after diff，不影响真实流量。

---

## 9. 命令面板 (Ctrl/Cmd+K)

MUI `Dialog` + 模糊搜索列表，覆盖全部操作与导航。

```
┌ ⌘K  Command Palette ───────────────────────────────┐
│ 🔍 > start                                          │
├────────────────────────────────────────────────────┤
│ ▶ Capture: Start listening                  Ctrl+R  │
│ ⏹ Capture: Stop listening                   Ctrl+. │
│ 🗑 Session: Clear all                                │
│ 🔒 HTTPS: Toggle decrypt for host…                  │
│ 📜 Certificate: Install / Trust CA                   │
│ 🧩 Driver: Switch mode (Proxifier/NFAPI/Tun)        │
│ 🎯 Filter: Apply saved "errors only"                │
│ 🧪 Composer: New REST request                       │
│ 📐 Layout: Switch left-right / top-bottom           │
│ 🎨 Theme: Toggle dark/light/system                  │
│ 🤖 MCP: Start automation server                     │
│ ⚙ Settings: Open HTTPS & TLS                        │
└────────────────────────────────────────────────────┘
```

命令分类：Capture / Session / Filter / HTTPS / Certificate / Driver / Proxy / Composer / Rules / Breakpoint / Layout / Theme / Settings / MCP / Help。支持最近使用与快捷键提示。

---

## 10. 过滤语法栏 (DSL)

顶栏过滤输入框使用键值 DSL，实时过滤当前视图（小集合）或转交后端索引搜索（大集合）。

**语法**
```
method:POST status:>=400 host:api.example.com type:json has:token process:chrome pid:1234 tls:true tag:login
```

**支持的字段**
| 字段 | 示例 | 含义 | 来源 |
|---|---|---|---|
| `method:` | `method:POST` | HTTP 方法 | `Method()` |
| `status:` | `status:200` `status:>=400` `status:4xx` | 响应码（支持比较/类别） | `GetResponseCode()` |
| `host:` | `host:api.example.com` `host:*.x.com` | 主机（通配） | `ServerAddress()` |
| `path:` | `path:/login` `path:~^/v\d/` | 路径（`~` 前缀=正则） | `URL()` |
| `type:` | `type:json` `type:image` | Content-Type 类别 | Header |
| `has:` | `has:token` | 任意位置（头/体/URL）含子串（后端索引） | 全文索引 |
| `process:` | `process:chrome` | 进程名 | `GetProcessName()` |
| `pid:` | `pid:1234` | 进程 ID | `PID()` |
| `tls:` | `tls:true` `tls:1.3` | 是否 TLS / 版本 | 部分需新建 |
| `proto:` | `proto:h2` `proto:ws` | 协议 | `Proto()` |
| `tag:` | `tag:login` | 用户标签/规则标签 | 标签系统（需新建） |
| `size:` | `size:>1mb` | 请求或响应大小 | body 长度 |
| `dur:` | `dur:>500` | 耗时 ms | timing（需新建） |
| `ip:` | `ip:10.0.0.5` | 远端 IP | 解析地址 |

**运算与组合**
- 空格 = AND；`OR` 关键字；`-` 前缀 = NOT（`-host:cdn.x.com`）。
- 引号包含空格：`has:"Bearer ey"`。
- 比较：`>= <= > < =`；类别：`2xx/3xx/4xx/5xx`；通配 `*`；正则 `~`。

**保存的过滤器 (Saved Filters)**
- 命名保存、置顶、设快捷键、在左侧「过滤视图」与命令面板出现。
- 自由文本（无字段前缀）= 跨 Host/Path/Body 的快捷全文（走后端索引）。

**高亮**
- 输入框语法着色（字段名/运算符/值不同色）；命中错误字段下划波浪线 + tooltip。
- 匹配结果在表格中高亮命中片段；非匹配行可「隐藏 / 灰显」二选一。

---

## 11. 设置中心

左侧分页导航 + 右侧表单（MUI `List` + `Tabs`/路由）。每页关键控件：

### General（常规）
- 语言（中/英）、启动行为（自动开始监听）、自动滚动默认、会话上限与落盘阈值、时间格式、单位。

### Capture（抓取）
- 监听端口、监听地址（本机/局域网）、抓取范围（全部/按进程/按域名白黑名单 → 映射 Scope）、协议开关（HTTP/WS/TCP/UDP）、MustTcp 全局透传开关与正则透传规则（`MustTcp` / `SetMustTcpRegexp`）、UDP/TCP 捕获选项。

### HTTPS & TLS（解密）
- 全局 HTTPS 解密开关；**按域名解密表**（add/remove/toggle，映射 `AddHttpCertificate` + Rules：仅发送/发送+解析/仅解析）。
- 出站指纹：RandomTLS 开关 (`SetRandomTLS`)、H2 指纹选择（`h2Config.go` 8 套）、整机一致浏览器指纹编排（需新建，绑定 cipher+H2 帧）。
- **SSLKEYLOGFILE / keylog**：开启并选择导出路径（需新建，底层 `KeyLogWriter` 就绪 `common.go:845`）。
- TLS 诊断显示：SNI/ALPN/版本/cipher/JA3/JA3S（部分需新建 surface，审计 §3）。

### Certificates（证书）
- 根 CA：生成 (`CreateCA`：Country/Org/OU/Province/CN/Locality/bits/NotAfter天)、查看 CN (`GetCommonName`)、导出 PEM/KEY/PUB/P12 (`ExportCA/ExportKEY/ExportPub/ExportP12`)、重新生成。
- 安装/信任向导（系统信任库，需新建信任探测与引导）；信任状态显示。
- mTLS 客户端证书：导入 P12 (`LoadP12Certificate`) 并按域名应用 (`AddHttpCertificate` Request 规则)；客户端认证档位 (`AddClientAuth`)、CA 池 (`AddCertPoolPath/Text`)。
- **合规提示**：明确「仅用于本人/授权设备」，不提供任何 pinning 绕过模块。

### Proxy（代理）
- 系统代理开关 (`Trisia/gosysproxy`)、手动代理模式、上游代理 (`SetAgent`：URL+超时)、PAC、绕过列表。

### DNS
- 自定义 DNS、DoH/DoT（若后端支持，否则标需新建）、Host 映射、解析缓存。

### Drivers（驱动）
- 模式选择 `OpenDrive`：None / Proxifier(0) / NFAPI(1) / Tun(2)；驱动安装状态、`.sys` 签名提示、需管理员提示（`winAdminRun.go`）；TUN 网卡配置（`songgao/water`）；WinDivert/NFAPI 资源校验。

### Rules（规则）
- 规则与组管理入口（详见 §8）、导入/导出规则集、默认颜色规则、命中日志保留策略。

### Appearance（外观）
- 主题（暗/亮/系统）、密度（紧凑/舒适）、布局方向（左右/上下）、字体与字号、表格列预设、行着色默认。

### Shortcuts（快捷键）
- 全部命令的快捷键绑定表、冲突检测、恢复默认、导出/导入。

### Automation & MCP（自动化）
- MCP 服务开关、监听地址/端口、鉴权 token、暴露的工具白名单（抓取控制/规则/导出）、连接状态与日志。脚本自动化入口、Webhook。

### Privacy（隐私）
- 敏感字段脱敏规则（Authorization/Cookie/Token 自动遮罩）、导出时脱敏、本地数据保留期、一键清空、诊断包内容控制（不含 secret）。
- **法律边界声明**：仅限本人设备/授权测试；禁止静默抓取、隐藏 CA、凭证窃取等。

### Advanced（高级）
- 存储后端（SQLite/Badger/Bolt，附选型说明）、搜索索引（Bleve/SQLite-FTS/自建倒排）、内存上限与自动落盘阈值、批量刷新间隔 (100–500ms)、日志级别、实验特性（HTTP/3 预留，审计 §5）、重置全部。

---

## 12. 新手引导

首启动 3 步向导（MUI `Stepper`），可随时从命令面板重开。

```
┌ Onboarding ───────────────────────────────────────────────────────────────┐
│  ①Start Proxy ───── ②Install & Trust CA ───── ③Choose Scope                 │
├────────────────────────────────────────────────────────────────────────────┤
│ Step 1: Start capture                                                        │
│   Listening port [2025]  Mode (System proxy ▾)   [▶ Start]                   │
│   ✓ System proxy configured automatically                                    │
│                                                                              │
│ Step 2: Install & trust the local CA   (only your device / authorized)       │
│   [Generate CA]  CN: SunnyPro Root  →  [Install to system]  Status: Trusted  │
│   ▸ Why? To decrypt HTTPS you authorized. We never bypass pinning or         │
│     hide the certificate.                                                     │
│                                                                              │
│ Step 3: Choose scope                                                         │
│   ( ) All traffic   (•) Only process [chrome ▾]   ( ) Only domains […]       │
│   [Finish]                                                                    │
└────────────────────────────────────────────────────────────────────────────┘
```

**HTTPS 解密自检页 (HTTPS Decrypt Check)**
- 一键检测：系统代理生效？CA 已安装？CA 受信任？目标域可解密？
- 逐项 ✓/✗ + 原因 + 修复按钮（重装 CA / 重设代理 / 切驱动）。
- 对 pinning / 不可解密：显示原因 + 诊断 + **合规上线建议**（如在自有 App 使用调试构建），绝不提供绕过。

**移动端抓包二维码页 (Mobile Capture)**
```
┌ Mobile Capture ───────────────────────────────┐
│ 1) Connect phone to same Wi-Fi                 │
│ 2) Set proxy →  LAN IP: 192.168.1.20  Port:2025│
│ 3) Download & trust CA:                         │
│        ┌───────────┐                            │
│        │ ░QR CODE░ │  http://192.168.1.20:2025/ │
│        │ ░░░░░░░░░ │  cert  (scan to download)  │
│        └───────────┘  [Download .cer] [.p12]    │
│ 4) iOS: Settings → Profile → Trust             │
│    Android: per-app debug build advice          │
│ ⚠ Only your own/authorized devices.            │
└────────────────────────────────────────────────┘
```
- 显示局域网 IP/端口、证书下载二维码与链接、平台分步指引、合规警示。

---

## 13. 错误体验

**统一错误卡规范**：每个错误必须含 **原因 + 修复建议 + 复制诊断**（遵循全局 No Silent Stop）。

```
┌ ⚠ Error: System proxy could not be set ────────────────────┐
│ 原因: 另一个代理工具占用了系统代理设置 (WinINET locked).     │
│ 修复建议:                                                    │
│   1. 关闭其它代理软件 (Fiddler/Clash…)                       │
│   2. 或改用驱动模式 NFAPI/Tun 绕过系统代理                   │
│ [重试] [打开代理设置] [切换到驱动模式] [📋 复制诊断]         │
└─────────────────────────────────────────────────────────────┘
```

「复制诊断」复制结构化诊断（OS、版本、端口、驱动状态、最近日志摘要），**不含任何 secret/token**（遵循隐私规则）。

**标准错误用例**
| 错误 | 原因 | 修复建议 |
|---|---|---|
| 系统代理设置失败 | 被其它工具占用/权限不足 | 关闭冲突工具 / 切驱动模式 / 提权 |
| 端口被占用 | 监听端口被占 | 改端口 / 结束占用进程（显示占用 PID） |
| CA 未受信任 | 证书未导入系统信任库 | 一键安装 + 信任向导，移动端给二维码 |
| 无管理员权限 | 驱动/系统代理需提权 | 「以管理员重启」按钮（`winAdminRun.go`） |
| 驱动加载失败 | `.sys` 未签名/被杀软拦/NDK 缺失 | 校验资源、加白名单、换模式、查看签名说明 |
| 证书 pinning 不可解密 | 目标 App 校验固定证书 | 显示原因+TLS 诊断+**合规上线建议**；不提供绕过 |
| Body 过大被截断 | 超出前端加载阈值 | 「下载到文件 / 分块加载 / 外部打开」 |
| 解密握手失败 | `unknown certificate` / 版本不支持（审计 §6） | 显示握手错误，建议透传 (MustTcp) 或检查客户端配置 |

---

## 14. 性能相关 UI 约定

- **虚拟滚动**：所有大列表（会话表、子消息、Hex、命中日志）虚拟化；渲染窗口 = 视口 + overscan。
- **批量刷新**：后端事件经环形缓冲，前端 **100–500ms** 合并一次 flush（`requestAnimationFrame` + 时间窗），避免高频重渲；可在 Advanced 调间隔。
- **后端分页/计数**：行总数、排序、搜索来自后端；前端绝不持有全量数组。
- **懒加载 body**：列表只存摘要；body/hex/preview 进详情时按需分块取（§4.3）。
- **骨架/加载态**：详情切换显骨架屏；分块加载显进度条；图片/媒体渐进加载。
- **背压指示**：当后端事件积压（生产 > 消费），状态栏 `Drop`/`Err` 上升并显示橙色「背压」徽标；UI 主动降频刷新；**抓包核心不丢包**（即使 UI 卡顿，后端继续落盘，前端追赶）。
- **大对象引用存储**：1GB body 引用化，绝不整体进前端；预览走 range 流。
- **内存上限**：前端 LRU 缓存窗口数据；后端内存超限自动落盘 (auto-spill)。

```
┌ Backpressure indicator (status bar) ──────────────┐
│ Drop:0  Err:3  ⏳Buffer:8.2k ▮▮▮▮▮▯▯▯  (UI throttled)│
└────────────────────────────────────────────────────┘
```

---

## 15. 组件清单与状态管理建议

### 15.1 各区域 MUI 组件映射

| 区域 | 主要组件 |
|---|---|
| 顶部工具栏 | `AppBar` `Toolbar` `IconButton` `ButtonGroup` `Chip` `Tooltip` `Autocomplete`(过滤) |
| 左侧导航 | `Drawer` `TreeView`(@mui/x-tree-view) `List` `Badge` `Checkbox` |
| 会话表格 | 自建虚拟表 (TanStack Virtual / react-virtuoso) + MUI `TableCell` 样式；`Menu`(右键) |
| 详情面板 | `Tabs` `Tab` `Card` `Table` Monaco (`@monaco-editor/react`) `Accordion` |
| 流视图 | 虚拟表 + `ToggleButtonGroup` `TextField`(发送) |
| 断点 | `List` `TextField` `Button` Monaco |
| Composer | `Tabs` `Select` `TextField` `Autocomplete` Monaco |
| 规则编辑器 | `TreeView` 条件行(`Select`+`TextField`) `Button` `Dialog`(文件选择经 Wails) |
| 命令面板 | `Dialog` + 模糊搜索 (cmdk / fuse.js) + `List` |
| 设置中心 | `List`(导航) `Switch` `Select` `Slider` `TextField` `RadioGroup` |
| 引导 | `Stepper` `Dialog` QRCode 组件 |
| 错误 | `Alert` `Snackbar` `Dialog` |
| 全局 | `ThemeProvider`/`CssVarsProvider` `Backdrop` `LinearProgress` `Skeleton` |

### 15.2 状态管理方案

- **服务器/会话数据**：不进全局 store。用「后端分页查询 + 窗口缓存」模式（可用 TanStack Query 管理分页/缓存/失效），数据所有权在 Go 后端。
- **UI 全局状态**：轻量 store（**Zustand**）管理主题、密度、布局、过滤、选中会话 id、面板尺寸、断点队列引用。
- **持久化**：偏好设置经 Wails 桥 (`Settings.Get/Set`) 落后端配置，非纯 localStorage。
- **派生状态**：选中详情、过滤结果计数等由后端返回，前端只缓存与渲染。
- 避免 Redux 重模板；避免把会话流放进 React state 触发整树重渲。

### 15.3 后端事件订阅模型（Wails）

直接 Go 包导入（审计推荐方案 a），通过 Wails Events 桥接 SunnyNet 回调（`SetGoCallback` / `ConnHTTP` / `ConnTCP` / `ConnWebSocket` / `ConnUDP`，见 `test.go`）：

```
SunnyNet callbacks (Go)         Wails Event Bus            Frontend (React)
──────────────────────         ───────────────            ─────────────────
ConnHTTP(...)  ──┐
ConnTCP(...)   ──┤  batch +     EventsEmit(               EventsOn(
ConnWS(...)    ──┤  ring buffer   "session.batch", [...]   "session.batch", fn)
ConnUDP(...)   ──┘  (100-500ms)   "session.update", {...}    → store.applyBatch()
                                  "breakpoint.new", {...}    → bpQueue.push()
                                  "metrics.tick", {...}      → statusBar
                                  "rule.hit", {...}          → hitLog
Pull (request/response):
  GetRows(offset,limit,filter) ◀── Events> Go bound method
  GetBodyChunk(id,offset,len)  ◀── lazy detail load
  GetStreamFrames(id,off,lim)  ◀── WS/TCP/UDP submessages
```

事件契约：
| 事件 | 方向 | 负载 |
|---|---|---|
| `session.batch` | push | 新会话摘要数组（批量，含 colorTag） |
| `session.update` | push | 会话状态/耗时/大小回填 (by id) |
| `breakpoint.new` | push | 断点拦截项 |
| `metrics.tick` | push | mem/cpu/drop/err/buffer/hits |
| `rule.hit` | push | 规则命中记录 |
| 绑定方法 `GetRows/GetBodyChunk/GetStreamFrames/Search` | pull | 分页/分块/索引查询 |

- **背压**：push 事件经 Go 侧环形缓冲合批；溢出时丢「UI 更新」而非「抓包数据」（数据已落盘），并上报 `drop` 计数。
- **类型安全**：Wails 生成 TS 绑定，前后端共享类型定义。

---

> 本规范与 SunnyNet 审计结论一致：已具备能力直接绑定，标注「需新建」项（timing/JA3 surface、keylog 导出、HAR 导出、标签系统、MCP、HTTP/3 拦截、信任探测等）需在 Go 后端补齐后再接 UI。前端严格遵守「仅展示+交互、绝不持有全量数据」的硬性性能与合规边界。
