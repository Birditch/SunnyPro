<div align="center">

# 🌩️ SunnyPro Debugger

**比 Fiddler / Charles / mitmproxy 更现代的跨进程抓包 · 调试桌面工具**

基于 [SunnyNet](https://github.com/qtgolang/SunnyNet) 二次开发 · Go 内核 · Wails + React + MUI 界面

<br/>

[![Platform](https://img.shields.io/badge/platform-Windows%20x64-0078D6?logo=windows&logoColor=white)](#-构建)
[![Go](https://img.shields.io/badge/Go-%E2%89%A51.24-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v2-DF0000)](https://wails.io)
[![React](https://img.shields.io/badge/React-Vite%20%2B%20MUI-61DAFB?logo=react&logoColor=white)](https://react.dev)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Based on SunnyNet](https://img.shields.io/badge/based%20on-SunnyNet-ff69b4)](https://github.com/qtgolang/SunnyNet)
[![Status](https://img.shields.io/badge/status-WIP%20开发中-orange)](#-路线图)

[特性](#-特性) · [架构](#-架构) · [快速开始](#-构建) · [文档](#-文档) · [合规边界](#-合法使用边界) · [致谢](#-致谢)

</div>

---

## ✨ 特性

> 目标:**保留 SunnyNet 全部能力**,并在 UI、性能、自动化、解密体验、规则系统、开发者体验上对标并超越 Fiddler / Charles / mitmproxy / Proxyman / HTTP Toolkit。

| | 能力 |
|---|---|
| 📡 **多协议** | HTTP · HTTPS · HTTP/2 · WebSocket · WSS · TCP · TLS-TCP · UDP · DNS / DoH(HTTP/3 预留) |
| 🧩 **抓包模式** | 系统代理一键开关 · 显式代理 · 进程级驱动(NFAPI / Proxifier / WinDivert-Tun)· 进程 / 域名 / IP / 端口过滤 |
| 🔐 **HTTPS 解密** | 一键生成 / 安装根 CA · 按域名开关 · mTLS(P12)· SSLKEYLOGFILE · 握手诊断(SNI / ALPN / JA3) |
| 🔎 **解码** | gzip · br · deflate · zstd · 多字符集 · Protobuf · gRPC · GraphQL · SSE · 图片 / 媒体预览 |
| 🛠 **调试** | 断点改包 · Mock · 重放 · Composer · Map Local / Remote · 弱网模拟 |
| 📐 **规则引擎** | 通配 / 正则匹配 · Header / Body 改写 · JSON Patch · 重定向 · 限速 · CORS 修复 |
| ⚡ **高性能** | 后端分页 + 虚拟滚动 · 大 Body 惰性分块 · 事件批量 / 背压 · 抓包内核与 UI 解耦,UI 卡顿不丢包 |
| 🤖 **自动化** | 本地 REST / SSE 事件流 · MCP 桥 · CLI(默认仅 `127.0.0.1`) |

> 🚧 当前进度:内核打通、单一模块化重构与构建链已完成;前端界面(Phase 2)开发中。详见 [路线图](#-路线图)。

---

## 🧱 架构

<table>
<tr><th>层</th><th>选型</th><th>职责</th></tr>
<tr><td>桌面壳</td><td><b>Wails v2</b></td><td>单一 Go 二进制,直接 import SunnyNet(非 C-ABI DLL)</td></tr>
<tr><td>数据平面</td><td><b>Go</b></td><td>SunnyNet 抓包内核 + 自建 engine / store / index / eventbus</td></tr>
<tr><td>前端</td><td><b>Vite + React + TS + MUI</b></td><td>仅展示与交互</td></tr>
<tr><td>平台</td><td><b>Windows x64</b></td><td>UCRT / Win10+</td></tr>
</table>

> **架构铁律:** 所有抓包 / 解密 / 规则 / 重放 / 驱动 / 证书 / 代理 / 存储 / 索引由 **Go 后端**完成;**JS 仅负责展示与交互,绝不承载核心抓包逻辑。**

```text
SunnyPro/
├── main.go · app.go        # Wails 入口 + 前后端桥
├── src/                    # 单一 Go 模块 (module SunnyPro)
│   ├── engine model store eventbus   # SunnyPro 自建数据平面
│   ├── sunnynet/           # SunnyNet 抓包内核(二开内置)
│   └── public http crypto tlsClient processdrv goscriptcode ...
├── frontend/               # Vite + React + MUI
└── docs/                   # 架构 / PRD / UI / 安全边界 设计文档
```

---

## 🚀 构建

> 仅支持 **Windows x64**。SunnyNet 内核为 CGO,**必须使用现代 mingw-w64 工具链**(自带的 TDM-GCC 10.3.0 与新版 Go 不兼容,产物无法加载)。

**环境:** Go ≥ 1.24 · Node ≥ 20 · [Wails CLI v2](https://wails.io) · [winlibs mingw-w64 GCC](https://winlibs.com)(UCRT,x86_64)

<details>
<summary><b>① 配置构建环境(每次 wails dev / build 前)</b></summary>

```bash
export PATH="<mingw64>/bin:$PATH"
export CC="<mingw64>/bin/gcc.exe"
export CXX="<mingw64>/bin/g++.exe"
export CGO_ENABLED=1
```
</details>

```bash
wails dev        # 开发(前端热重载)
wails build      # 产出可分发的 SunnyPro.exe
```

**仅后端编译 / 测试:**

```bash
go build ./src/...        # 编译
go test  ./src/engine/    # 内核冒烟测试
```

---

## 📚 文档

| 文档 | 内容 |
|---|---|
| [🏛 架构审计与技术方案](docs/ARCHITECTURE_REVIEW.md) | 能力映射 · API 表 · 数据流 · 选型 · 路线图 |
| [📋 产品需求 (PRD)](docs/PRODUCT_REQUIREMENTS.md) | 17 章可验收需求 |
| [🎨 UI / UX 设计规范](docs/UI_SPEC.md) | 布局 · 线框 · 过滤 DSL · 设置中心 |
| [🛡 安全与合法使用边界](docs/SECURITY_BOUNDARIES.md) | 合规定义 · 禁止清单 · pinning 诊断 |

---

## 🛡 合法使用边界

> SunnyPro **仅用于**:用户自有设备 / 自有应用、企业授权测试、接口调试、自动化测试、安全研究。

**严禁**:静默 / 后台抓取 · 绕过授权 · 绕过第三方 App 证书固定 · 窃取凭证 · 隐藏安装 CA · 规避系统安全提示。
遇到证书固定 / 不可解密流量,只显示**原因 + 诊断 + 合规接入建议**,绝不提供绕过模块。详见 [安全边界文档](docs/SECURITY_BOUNDARIES.md)。

---

## 🗺 路线图

- [x] 内核打通 + 工具链(Go 1.26 + winlibs GCC)
- [x] 单一 `SunnyPro` 模块 · `src/` 统一 · Windows-only 精简
- [x] 后端数据平面(engine / store / eventbus / 统一 SessionModel)
- [ ] **Phase 2**:Vite + React + MUI 界面(会话表 / 详情 / 工具栏 / 状态栏)
- [ ] 解码视图 · 断点 / 重放 / 规则引擎 · SQLite + FTS5 · HAR 导出 · 解密 UX

---

## 📌 二次开发声明

**SunnyPro 是基于开源项目 [qtgolang/SunnyNet](https://github.com/qtgolang/SunnyNet) 的二次开发(二开)项目。**

- 底层抓包 / 解密 / 驱动 / 证书 / 代理 / 脚本引擎等**数据平面能力来自 SunnyNet**,源码以合并方式内置于 `src/`。
- SunnyNet 采用 **MIT License**,版权归原作者 **秦天 (Copyright © 2025 秦天)**;本项目**完整保留**其许可证与版权声明(见 [`src/sunnynet/LICENSE`](src/sunnynet/LICENSE) 与 [`NOTICE.md`](NOTICE.md))。
- 上游地址:**https://github.com/qtgolang/SunnyNet**

---

## 📄 许可证

本项目以 **[MIT License](LICENSE)** 开源。内置 SunnyNet 同为 MIT(© 2025 秦天),其余第三方组件归属见 [`NOTICE.md`](NOTICE.md)。

---

## 🙏 致谢

- 感谢 [**SunnyNet**](https://github.com/qtgolang/SunnyNet) 及其作者 **秦天** 提供的强大网络中间件内核。
- 感谢 [**JetBrains**](https://www.jetbrains.com/) 为本开源项目提供免费的 IDE 许可证 —— 这给了我极大的开发动力。🚀

<div align="center">
<br/>
<a href="https://www.jetbrains.com/"><img src="https://resources.jetbrains.com/storage/products/company/brand/logos/jetbrains.svg" alt="JetBrains" height="56"/></a>
<br/><br/>
<sub>Made with ❤️ for developers · 仅供合法授权的调试与安全研究使用</sub>
</div>
