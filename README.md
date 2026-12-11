# jvlang-relay-go — Go CLI & Client for LLM API Relay Uptime (775 Relays Daily)

[![Go Reference](https://pkg.go.dev/badge/github.com/2EU55/jvlang-relay-go.svg)](https://pkg.go.dev/github.com/2EU55/jvlang-relay-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> **2026-12-11 Live Benchmark**: Across **775** monitored third-party LLM API relays, only **360 (46.5%)** are online today, **2** went offline this week, and **413 (53.3%)** have been unreachable for 3+ consecutive days. Always verify live green status before recharging at [jvlangai.com/alive](https://jvlangai.com/alive?utm_source=pkg_go_dev&utm_campaign=g1030-20).

## Quick Install (Go / Homebrew / Zero-Install Remote MCP)

```bash
# 1. Go CLI (DR 91 pkg.go.dev indexed)
go install github.com/2EU55/jvlang-relay-go/cmd/jvlang-relay@v0.1.0

# 2. macOS / Linux Homebrew Tap
brew install 2EU55/tap/jvlang-relay

# 3. Zero-Install Remote HTTP MCP (Claude Code / Cursor / Windsurf)
claude mcp add --transport http jvlang https://jvlangai.com/mcp
```

## CLI Usage

```bash
jvlang-relay summary
jvlang-relay check 128api
jvlang-relay top claude -limit 10
jvlang-relay -json summary
```

## Interactive Web Tools (100% Local, Zero API Key Upload)

- **中文版（企业合规开票选型 + Dify/n8n/Trae/Windsurf 报错急救 & OpenAI⇄Anthropic curl 转换器）**: https://2eu55.github.io/jvlang-relay-go/
- **Global English Edition**: https://2eu55.github.io/jvlang-relay-go/en.html
- **EEA Europe Edition (IT / ES / DE / EN · EUR + 19%–25% EU VAT & GDPR)**: https://2eu55.github.io/jvlang-relay-go/eea-eu.html

## 2026-12-11 Enterprise Compliance & API Gateway Comparison

| Track | Invoice / GDPR | Monthly Cost Benchmark | Best For | Official / Live Link |
| :--- | :--- | :--- | :--- | :--- |
| **Alibaba Cloud Bailian Coding Plan** | China VAT Special Invoice | ¥39–¥499/mo (Token Plan) | Domestic teams needing corporate invoices | [Verify Plan](https://jvlangai.com/go/aliyun-coding-plan?utm_source=pkg_go_dev) |
| **Tencent Cloud WorkBuddy / Lighthouse** | China VAT / HK-SG-Frankfurt VPC | ¥20–¥40/mo self-host / ¥198/seat | Self-hosted New-API/LiteLLM & enterprise compliance | [Verify Cloud](https://jvlangai.com/go/tencent-cloud-cps?utm_source=pkg_go_dev) |
| **Verified Stable Relays (360 Online)** | Pay-as-you-go (0.1x Cache check) | Check live per-1M token quote | Multi-model Claude/Codex/Gemini heavy coding | [Live 360 Green List](https://jvlangai.com/alive?utm_source=pkg_go_dev) |
| **Official Account / Pro Top-Up** | Direct official tier | Fixed monthly subscription | Zero proxy debugging / light-medium daily use | [Compare Plans](https://jvlangai.com/gpt-recharge?utm_source=pkg_go_dev) |

## Security & Neutrality

- **Zero API Key Upload**: This Go module only fetches the public aggregated JSON snapshot `https://jvlangai.com/assets/v2/data/alive.json`.
- **Objective Ordering**: All relay rankings follow strictly objective public metrics (consecutive online streak & public quote count).
