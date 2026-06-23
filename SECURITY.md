# 安全策略 / Security Policy

## 报告漏洞 / Reporting a vulnerability

请**不要**在公开 issue 中报告安全漏洞。
请通过 GitHub 的 **[Security Advisories](../../security/advisories/new)**(私密)提交,或联系维护者私下沟通。

我们会尽快确认并修复。负责任披露:在修复发布前请勿公开细节。

## 适用范围与立场

SunnyPro 是一款**防御性 / 授权用途**的网络调试工具,基于 [SunnyNet](https://github.com/qtgolang/SunnyNet)。

它**仅用于**:用户自有设备/应用、企业授权测试环境、接口调试、自动化测试、安全研究。

它**明确不提供**:静默/后台抓取、授权绕过、第三方 App 证书固定(cert-pinning)绕过、凭据窃取、隐藏安装 CA、规避操作系统安全提示等能力。遇到不可解密流量,仅显示原因、诊断与合规接入建议。

完整边界见 [docs/SECURITY_BOUNDARIES.md](docs/SECURITY_BOUNDARIES.md)。任何试图将本项目改造为绕过/窃取/隐蔽用途的贡献都不会被接受。

## 支持的版本

| 版本 | 支持 |
|---|---|
| 最新 Release / `main` | ✅ |
| 旧版本 / `nightly` 预发布 | ⚠️ 尽力而为 |
