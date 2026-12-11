package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// DefaultSnapshotURL points to the public aggregated daily uptime snapshot.
const DefaultSnapshotURL = "https://jvlangai.com/assets/v2/data/alive.json"

// SiteBaseURL is the canonical verification host.
const SiteBaseURL = "https://jvlangai.com"

// Station represents a single monitored LLM API relay summary entry.
type Station struct {
	Name       string   `json:"n"`
	Host       string   `json:"h"`
	DetailPath string   `json:"d"`
	HasRates   bool     `json:"hr"`
	Quotes     int      `json:"q"`
	CheckedAt  string   `json:"t"`
	StreakOK   int      `json:"ok"`
	StreakFail int      `json:"fail"`
	ModelKeys  []string `json:"mk"`
	Models     []string `json:"ml"`
	GoPath     string   `json:"o"`
}

// Snapshot is the daily aggregated status document from jvlangai.com.
type Snapshot struct {
	Day           string    `json:"day"`
	Stable        []Station `json:"s"`
	RecentOffline []Station `json:"r"`
	Warning       []Station `json:"w"`
}

// Summary returns aggregate counts and online ratio for the snapshot.
type Summary struct {
	Day           string  `json:"day"`
	Total         int     `json:"total"`
	Stable        int     `json:"stable"`
	RecentOffline int     `json:"recentOffline"`
	Warning       int     `json:"warning"`
	OnlineRatePct float64 `json:"onlineRatePct"`
	VerifyURL     string  `json:"verifyUrl"`
}

// FetchSnapshot retrieves the latest public uptime snapshot using the provided HTTP client.
func FetchSnapshot(ctx context.Context, client *http.Client) (*Snapshot, error) {
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, DefaultSnapshotURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "jvlang-relay-go/0.1.0 (+https://jvlangai.com/alive)")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from %s", resp.StatusCode, DefaultSnapshotURL)
	}

	var snap Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// Summarize computes total, online, recent offline, and warning counts.
func (s *Snapshot) Summarize() Summary {
	if s == nil {
		return Summary{VerifyURL: SiteBaseURL + "/alive?utm_source=pkg_go_dev"}
	}
	total := len(s.Stable) + len(s.RecentOffline) + len(s.Warning)
	rate := 0.0
	if total > 0 {
		rate = float64(len(s.Stable)) * 100.0 / float64(total)
	}
	return Summary{
		Day:           s.Day,
		Total:         total,
		Stable:        len(s.Stable),
		RecentOffline: len(s.RecentOffline),
		Warning:       len(s.Warning),
		OnlineRatePct: rate,
		VerifyURL:     SiteBaseURL + "/alive?utm_source=pkg_go_dev",
	}
}

// LookupResult holds a station match and its status category.
type LookupResult struct {
	Status    string  `json:"status"`
	Station   Station `json:"station"`
	VerifyURL string  `json:"verifyUrl"`
}

// FindStation searches stable, recently offline, and warning lists by host or name substring.
func (s *Snapshot) FindStation(query string) ([]LookupResult, error) {
	if s == nil {
		return nil, errors.New("nil snapshot")
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil, errors.New("empty query")
	}
	var out []LookupResult
	match := func(st Station, status string) {
		if strings.Contains(strings.ToLower(st.Host), q) || strings.Contains(strings.ToLower(st.Name), q) {
			verify := SiteBaseURL + st.DetailPath
			if st.DetailPath == "" {
				verify = SiteBaseURL + "/alive"
			}
			out = append(out, LookupResult{
				Status:    status,
				Station:   st,
				VerifyURL: verify + "?utm_source=pkg_go_dev",
			})
		}
	}
	for _, st := range s.Stable {
		match(st, "online_stable")
	}
	for _, st := range s.RecentOffline {
		match(st, "recent_offline")
	}
	for _, st := range s.Warning {
		match(st, "warning_3d_plus")
	}
	if len(out) > 10 {
		out = out[:10]
	}
	return out, nil
}

// TopStable returns up to limit stable relays supporting modelKey (or all if empty),
// ordered objectively by quote count descending.
func (s *Snapshot) TopStable(modelKey string, limit int) []Station {
	if s == nil {
		return nil
	}
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	mk := strings.ToLower(strings.TrimSpace(modelKey))
	var list []Station
	for _, st := range s.Stable {
		if mk == "" {
			list = append(list, st)
			continue
		}
		for _, k := range st.ModelKeys {
			if strings.ToLower(k) == mk {
				list = append(list, st)
				break
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Quotes != list[j].Quotes {
			return list[i].Quotes > list[j].Quotes
		}
		return list[i].Host < list[j].Host
	})
	if len(list) > limit {
		list = list[:limit]
	}
	return list
}
