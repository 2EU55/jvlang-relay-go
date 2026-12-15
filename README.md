# jvlang-relay

[![Go Reference](https://pkg.go.dev/badge/github.com/2EU55/jvlang-relay-go.svg)](https://pkg.go.dev/github.com/2EU55/jvlang-relay-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Zero-dependency Go CLI and library for checking third-party LLM API relay uptime and public quote counts from the terminal.

## What it does

- **Standard library only**: compiles to a single small binary with zero third-party Go dependencies.
- **Quick terminal checks**: view daily summary counts, look up a relay by domain or name, or list stable relays filtered by model family.
- **Script-friendly**: supports `-json` output for piping into `jq` or CI checks.
- **Read-only & keyless**: fetches a public JSON snapshot without requiring any API key or account.

## Install

### Go

```bash
go install github.com/2EU55/jvlang-relay-go/cmd/jvlang-relay@v0.1.0
```

### Homebrew (macOS / Linux)

```bash
brew install 2EU55/tap/jvlang-relay
```

## Usage

```bash
# Daily overview across monitored relays
jvlang-relay summary

# Look up a specific relay by domain or name
jvlang-relay check example-relay.com

# List top stable relays (optional model filter: claude, gpt, gemini, deepseek)
jvlang-relay -limit 5 top claude

# JSON output for scripting
jvlang-relay -json summary
```

### Example output

```text
$ jvlang-relay summary
jvlangai.com LLM API Relay Uptime (2026-12-15)
  Monitored:       777
  Online Stable:   359 (46.2%)
  Recent Offline:  2
  3d+ Warning:     416
```

## Go Library

```go
package main

import (
	"context"
	"fmt"
	"log"

	relay "github.com/2EU55/jvlang-relay-go"
)

func main() {
	snap, err := relay.FetchSnapshot(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	sum := snap.Summarize()
	fmt.Printf("%s: %d/%d online (%.1f%%)\n", sum.Day, sum.Stable, sum.Total, sum.OnlineRatePct)
}
```

## Data Source & Limitations

- Reads the public daily JSON snapshot at `https://jvlangai.com/assets/v2/data/alive.json` (web view: [jvlangai.com/alive](https://jvlangai.com/alive)).
- No API keys, credentials, or local files are read or uploaded.
- Status reflects daily HTTP reachability checks of relay websites only; it does not verify live API completion pass-through or guarantee fund safety.

## License

[MIT](LICENSE)
