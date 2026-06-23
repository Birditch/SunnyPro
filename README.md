# SunnyPro Debugger

> 一款基于 [SunnyNet](https://github.com/qtgolang/SunnyNet) 的现代化跨进程抓包 / 调试桌面工具。
> 目标:在保留 SunnyNet 全部能力的基础上,于 UI、性能、自动化、解密体验、规则系统、开发者体验上对标并超越 Fiddler / Charles / mitmproxy / Proxyman / HTTP Toolkit。

---

## 📌 二次开发声明 (Fork / Secondary Development)

**SunnyPro 是基于开源项目 [qtgolang/SunnyNet](https://github.com/qtgolang/SunnyNet) 的二次开发(二开)项目。**

- 底层网络抓包 / 解密 / 驱动 / 证书 / 代理 / 脚本引擎等**数据平面能力来自 SunnyNet**,源码以直接合并的方式内置于本仓库 `src/`(原 `github.com/qtgolang/SunnyNet`)。
- SunnyNet 采用 **MIT License**,版权归原作者 **秦天 (Copyright (c) 2025 秦天)** 所有。本项目**完整保留**其许可证与版权声明(见 [`src/sunnynet/LICENSE`](src/sunnynet/LICENSE) 与 [`NOTICE.md`](NOTICE.md))。
- SunnyPro 自身亦以 **MIT License** 开源(见 [`LICENSE`](LICENSE))。
- 在此向 SunnyNet 原作者及社区致谢。🙏

> 上游项目地址 / Upstream: **https://github.com/qtgolang/SunnyNet**

---

## 🧱 技术架构

| 层 | 选型 |
|---|---|
| 桌面壳 | **Wails v2**(单一 Go 二进制,直接 import SunnyNet) |
| 后端 / 数据平面 | **Go**(SunnyNet 抓包内核 + 自建 store / index / eventbus / engine 适配层) |
| 前端 | **Vite + React + TypeScript + MUI**(仅负责展示与交互) |
| 平台 | **Windows (x64)** |

铁律:**所有抓包 / 解密 / 规则 / 重放 / 驱动 / 证书 / 代理 / 存储 / 索引由 Go 后端完成;JS 仅负责展示与交互,绝不承载核心抓包逻辑。**

目录结构:

```
SunnyPro/
├── main.go / app.go        # Wails 应用入口 + 前后端桥
├── src/                    # Go 源码(单一 SunnyPro 模块)
│   ├── engine/ model/ store/ eventbus/   # SunnyPro 自建数据平面
│   ├── sunnynet/           # SunnyNet 抓包内核(二开内置)
│   └── ... public/ http/ crypto/ tlsClient/ ...  # SunnyNet 其余包
├── frontend/               # Vite + React + MUI
└── docs/                   # 架构 / PRD / UI / 安全边界 设计文档
```

---

## 🛠 构建 (Build)

> 仅支持 Windows x64。SunnyNet 内核为 CGO,**必须使用现代 mingw-w64 工具链**(自带的 TDM-GCC 10.3.0 与新版 Go 不兼容,产物无法加载)。

依赖:Go ≥ 1.24、Node ≥ 20、[Wails CLI v2](https://wails.io)、winlibs mingw-w64 GCC(UCRT,x86_64)。

```bash
# 构建环境(每次 wails dev / wails build 前设置)
export PATH="<mingw64>/bin:$PATH"
export CC="<mingw64>/bin/gcc.exe"
export CXX="<mingw64>/bin/g++.exe"
export CGO_ENABLED=1

wails dev      # 开发(热重载)
wails build    # 产出可分发的 SunnyPro.exe
```

后端编译 / 测试:

```bash
go build ./src/...           # 编译
go test ./src/engine/        # 运行内核冒烟测试
```

---

## 📚 文档

- [架构审计与技术方案](docs/ARCHITECTURE_REVIEW.md)
- [产品需求 (PRD)](docs/PRODUCT_REQUIREMENTS.md)
- [UI / UX 设计规范](docs/UI_SPEC.md)
- [安全与合法使用边界](docs/SECURITY_BOUNDARIES.md)

---

## ⚖️ 合法使用边界

SunnyPro **仅用于**:用户自有设备 / 自有应用、企业授权测试环境、接口调试、自动化测试、安全研究。

**不得**用于:静默 / 后台抓取、绕过授权、绕过第三方 App 证书固定、窃取凭证、隐藏安装 CA、规避系统安全提示等。遇到证书固定 / 不可解密流量,仅显示原因、诊断与合规接入建议。详见 [安全边界文档](docs/SECURITY_BOUNDARIES.md)。

---

## 📄 许可证

- 本项目(SunnyPro):**MIT License** — 见 [`LICENSE`](LICENSE)。
- 内置 SunnyNet:**MIT License, Copyright (c) 2025 秦天** — 见 [`src/sunnynet/LICENSE`](src/sunnynet/LICENSE)、[`NOTICE.md`](NOTICE.md)。
