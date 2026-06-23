# 贡献指南 / Contributing

感谢你对 **SunnyPro** 的兴趣!本项目是基于 [SunnyNet](https://github.com/qtgolang/SunnyNet) 的二次开发项目,以 MIT 协议开源。

## ⚖️ 合法使用前提

参与贡献即表示你理解并认同:SunnyPro 仅用于**自有设备/应用、企业授权测试、接口调试、自动化测试、安全研究**。
**不接受**任何引入静默抓取、授权绕过、第三方证书固定绕过、凭据窃取、隐藏 CA、规避系统安全提示等功能的贡献。详见 [docs/SECURITY_BOUNDARIES.md](docs/SECURITY_BOUNDARIES.md)。

## 🛠 开发环境(Windows x64)

- Go ≥ 1.24
- Node ≥ 20
- [Wails CLI v2](https://wails.io)
- **现代 mingw-w64 (UCRT) GCC** —— 关键:SunnyNet 内核为 CGO,自带的 TDM-GCC 10.3.0 与新版 Go 不兼容,产物无法加载。请使用 [winlibs](https://winlibs.com) 或 MSYS2 `ucrt64` 的 GCC。

```bash
# 每次构建前设置工具链环境
export PATH="<mingw64>/bin:$PATH"
export CC="<mingw64>/bin/gcc.exe"
export CXX="<mingw64>/bin/g++.exe"
export CGO_ENABLED=1

wails dev      # 开发热重载
wails build    # 产出 build/bin/SunnyPro.exe
```

本地验证(提交前):

```bash
go build ./src/engine/... ./src/sunnynet/...
go vet ./src/engine/... ./src/model/... ./src/store/... ./src/eventbus/...
go test ./src/engine/
cd frontend && npm ci && npm run build
```

## 🧭 代码规范

- **Go**:遵循标准约定 —— 导出标识符 `PascalCase`(公开 API),非导出 `camelCase`(内部)。`gofmt` 必过。不要为"统一外观"而强行导出内部类型。
- **前端 (TS/React)**:组件 / 类型 / 类一律 `PascalCase`;文件与目录小写。
- **不改动 vendored 代码**(`src/sunnynet` 之外的 `src/tlsClient`、`src/goscriptcode/yaegi`、`src/crypto`、`src/http` 等)除非为必要的工具链兼容补丁,并需在 PR 中说明。
- **保留 SunnyNet 的 MIT 许可与署名**([src/sunnynet/LICENSE](src/sunnynet/LICENSE))。

## 🔀 分支与 PR 流程

1. 从 `main` 切出特性分支(`feat/...`、`fix/...`)。
2. 提交信息建议用 [Conventional Commits](https://www.conventionalcommits.org/)(`feat:`、`fix:`、`docs:`…)。
3. 推送后开 PR 到 `main`,填写 PR 模板,确保 **CI 全绿**。
4. `main` 受保护:需至少 1 个 review + 状态检查通过方可合并。

## 🐛 反馈

- 缺陷 / 功能:走 [Issues](../../issues)(已提供模板)。
- 安全漏洞:**请勿公开 issue**,见 [SECURITY.md](SECURITY.md)。
