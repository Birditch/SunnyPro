<!-- 感谢贡献!请填写以下内容,确保 CI 通过后再请求合并。 -->

## 变更说明 / Summary

<!-- 这个 PR 做了什么,为什么 -->

## 类型 / Type

- [ ] 🐛 Bugfix
- [ ] ✨ Feature
- [ ] ♻️ Refactor
- [ ] 📝 Docs
- [ ] 🔧 Chore / CI

## 关联 issue / Linked issues

<!-- Closes #123 -->

## 自检 / Checklist

- [ ] `go build ./src/engine/... ./src/sunnynet/...` 通过(Windows + 现代 mingw-w64)
- [ ] `go vet` 与 `go test ./src/engine/` 通过
- [ ] 前端 `npm run build` 通过(如涉及前端)
- [ ] 未破坏 SunnyNet 原有能力,保留 MIT 许可与署名
- [ ] 遵守 [合法使用边界](docs/SECURITY_BOUNDARIES.md),未引入绕过/静默/隐藏类功能
- [ ] Go 遵循标准命名(导出 PascalCase / 非导出 camelCase);前端类型/组件 PascalCase
