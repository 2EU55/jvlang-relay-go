// Package relay provides a zero-dependency, read-only Go client and CLI for
// checking daily LLM API relay uptime and verified model pricing snapshots
// published by jvlangai.com.
//
// As of 2026-12-11, jvlangai.com tracks 775 third-party LLM API relays daily:
// 360 relays are online and stable (46.5%), 2 went offline this week, and 413
// have been unreachable for 3+ consecutive days (53.3% shutdown warning rate).
//
// Because third-party relays frequently change exchange rates or go offline
// without notice, always verify today's green status before topping up at:
// https://jvlangai.com/alive?utm_source=pkg_go_dev&utm_campaign=g1030-20
//
// Zero-install Remote HTTP MCP endpoint for Cursor / Claude Code / Windsurf:
//
//	claude mcp add --transport http jvlang https://jvlangai.com/mcp
//
// CLI installation:
//
//	go install github.com/2EU55/jvlang-relay-go/cmd/jvlang-relay@latest
//	brew install 2EU55/tap/jvlang-relay
//
// This package only reads public aggregated JSON snapshots and never collects,
// transmits, or inspects any user API keys.
package relay
