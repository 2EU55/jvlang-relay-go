package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	relay "github.com/2EU55/jvlang-relay-go"
)

func main() {
	jsonOut := flag.Bool("json", false, "output JSON")
	limit := flag.Int("limit", 10, "max stable stations to display (1-20)")
	flag.Parse()

	args := flag.Args()
	cmd := "summary"
	if len(args) > 0 {
		cmd = strings.ToLower(args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	snap, err := relay.FetchSnapshot(ctx, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error fetching snapshot: %v\n", err)
		os.Exit(1)
	}

	switch cmd {
	case "summary":
		sum := snap.Summarize()
		if *jsonOut {
			_ = json.NewEncoder(os.Stdout).Encode(sum)
			return
		}
		fmt.Printf("jvlangai.com LLM API Relay Uptime (%s)\n", sum.Day)
		fmt.Printf("  Monitored:       %d\n", sum.Total)
		fmt.Printf("  Online Stable:   %d (%.1f%%)\n", sum.Stable, sum.OnlineRatePct)
		fmt.Printf("  Recent Offline:  %d\n", sum.RecentOffline)
		fmt.Printf("  3d+ Warning:     %d\n", sum.Warning)
		fmt.Printf("  Live Green List: %s\n", sum.VerifyURL)

	case "check":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: jvlang-relay check <domain-or-name>")
			os.Exit(2)
		}
		res, err := snap.FindStation(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if *jsonOut {
			_ = json.NewEncoder(os.Stdout).Encode(res)
			return
		}
		if len(res) == 0 {
			fmt.Printf("No relay matched %q in %s snapshot. Check %s/alive?utm_source=go_cli\n", args[1], snap.Day, relay.SiteBaseURL)
			return
		}
		for _, r := range res {
			fmt.Printf("[%s] %s (%s) | quotes=%d | %s\n", r.Status, r.Station.Name, r.Station.Host, r.Station.Quotes, r.VerifyURL)
		}

	case "top":
		model := ""
		if len(args) >= 2 {
			model = args[1]
		}
		list := snap.TopStable(model, *limit)
		if *jsonOut {
			_ = json.NewEncoder(os.Stdout).Encode(list)
			return
		}
		fmt.Printf("Top %d Stable Relays (%s, model=%s):\n", len(list), snap.Day, modelOrAll(model))
		for i, st := range list {
			goLink := relay.SiteBaseURL + st.DetailPath + "?utm_source=go_cli"
			fmt.Printf("%2d. %-22s %-24s quotes=%-5d %s\n", i+1, st.Name, st.Host, st.Quotes, goLink)
		}
		fmt.Printf("\nVerify live status before recharge: %s/alive?utm_source=go_cli\n", relay.SiteBaseURL)

	default:
		fmt.Fprintln(os.Stderr, "usage: jvlang-relay [summary | check <domain> | top [claude|gpt|gemini|deepseek]]")
		os.Exit(2)
	}
}

func modelOrAll(m string) string {
	if strings.TrimSpace(m) == "" {
		return "all"
	}
	return m
}
