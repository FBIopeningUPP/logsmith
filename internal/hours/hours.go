// Package hours reads tracked coding time from Hackatime for one project.
package hours

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// BaseURL is the Hackatime API root.
const BaseURL = "https://hackatime.hackclub.com"

// GapCap is how much wall clock a single gap between heartbeats may add,
// matching Hackatime's own duration rule.
const GapCap = 120

// Heartbeat is the subset of a Hackatime heartbeat we use.
type Heartbeat struct {
	Time    float64 `json:"time"`
	Project string  `json:"project"`
}

// Day is tracked seconds on one local date.
type Day struct {
	Date    string
	Seconds int
}

// Stats is the result of a fetch.
type Stats struct {
	Project string
	Days    []Day
	Total   int
	Err     error
}

// Hours renders a second count as "1h 20m".
func Hours(seconds int) string {
	if seconds <= 0 {
		return "0m"
	}
	h, m := seconds/3600, (seconds%3600)/60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

// Durations groups heartbeats of one project into per-day seconds, applying
// Hackatime's rule: each heartbeat adds the gap to the previous one, capped.
func Durations(hbs []Heartbeat, project string, loc *time.Location) []Day {
	if loc == nil {
		loc = time.Local
	}
	byDay := map[string][]float64{}
	want := strings.ToLower(project)

	for _, hb := range hbs {
		if want != "" && strings.ToLower(hb.Project) != want {
			continue
		}
		d := time.Unix(int64(hb.Time), 0).In(loc).Format("2006-01-02")
		byDay[d] = append(byDay[d], hb.Time)
	}

	days := make([]Day, 0, len(byDay))
	for date, times := range byDay {
		sort.Float64s(times)
		seconds := 0.0
		for i := 1; i < len(times); i++ {
			gap := times[i] - times[i-1]
			if gap > GapCap {
				gap = GapCap
			}
			seconds += gap
		}
		days = append(days, Day{Date: date, Seconds: int(seconds)})
	}
	sort.Slice(days, func(a, b int) bool { return days[a].Date > days[b].Date })
	return days
}

// Load fetches the last n days of heartbeats and reduces them to this project.
func Load(root, project string, days int) Stats {
	st := Stats{Project: project}

	key := apiKey(root)
	if key == "" {
		st.Err = fmt.Errorf("no api_key in .wakatime.cfg")
		return st
	}

	end := time.Now()
	start := end.AddDate(0, 0, -days)
	url := fmt.Sprintf("%s/api/v1/my/heartbeats?start_time=%s&end_time=%s",
		BaseURL, start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339))

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		st.Err = err
		return st
	}
	req.Header.Set("Authorization", "Bearer "+key)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		st.Err = err
		return st
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		st.Err = fmt.Errorf("hackatime returned %s", resp.Status)
		return st
	}

	var body struct {
		Heartbeats []Heartbeat `json:"heartbeats"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		st.Err = err
		return st
	}

	st.Days = Durations(body.Heartbeats, project, time.Local)
	for _, d := range st.Days {
		st.Total += d.Seconds
	}
	return st
}

// Today returns tracked seconds for the local date.
func (s Stats) Today() int {
	today := time.Now().Format("2006-01-02")
	for _, d := range s.Days {
		if d.Date == today {
			return d.Seconds
		}
	}
	return 0
}

// apiKey reads the Hackatime key from the project config, then the global one.
func apiKey(root string) string {
	for _, path := range []string{
		filepath.Join(root, ".wakatime.cfg"),
		filepath.Join(home(), ".wakatime.cfg"),
	} {
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			key, value, ok := strings.Cut(line, "=")
			if !ok || strings.TrimSpace(strings.ToLower(key)) != "api_key" {
				continue
			}
			if v := strings.TrimSpace(value); v != "" {
				return v
			}
		}
	}
	return ""
}

func home() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}
