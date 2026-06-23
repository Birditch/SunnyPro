# NOTICE — 第三方组件与二次开发声明

SunnyPro 是基于 **[SunnyNet](https://github.com/qtgolang/SunnyNet)** 的二次开发(二开)项目。
本文件依据各开源许可证要求,声明内置的第三方组件及其版权归属。

## 核心(二开基础)

**SunnyNet**
- 上游 / Upstream: https://github.com/qtgolang/SunnyNet
- 许可证 / License: **MIT License**
- 版权 / Copyright: **Copyright (c) 2025 秦天**
- 位置: `src/sunnynet/` 以及 `src/` 下随之合并的各包(`public`、`http`、`crypto`、`tlsClient`、`processdrv`、`goscriptcode` 等)
- 许可证全文: [`src/sunnynet/LICENSE`](src/sunnynet/LICENSE)

> SunnyNet 的 MIT 许可证与版权声明已完整保留,未作删除或更改。

## 其余内置第三方库

以下库随 SunnyNet 一并内置于 `src/`(或经 `go.mod` 引入),其各自许可证以对应源码目录中的声明为准:

| 组件 | 用途 | 许可证(以源码为准) | 位置 |
|---|---|---|---|
| traefik/yaegi | Go 脚本解释器 | Apache-2.0 | `src/goscriptcode/yaegi/` |
| cloudflare/circl | 密码学库 | BSD-3-Clause | `src/tlsClient/circl/` |
| bogdanfinn/utls, tls-client | TLS 指纹 / 客户端 | BSD-3-Clause / MIT | `src/tlsClient/` |
| Go 标准库 fork(crypto/tls, net/http) | HTTP2 / TLS 定制 | BSD-3-Clause | `src/crypto/`, `src/http/` |
| 其余 Go 依赖 | 见 `go.mod` | 各自许可证 | module cache |

如发现归属信息有误或缺失,欢迎指正。本项目以 MIT 协议开源(见 [`LICENSE`](LICENSE))。
