package hours

import (
	"testing"
	"time"
)

func TestDurationsCapsGapsAndFiltersProject(t *testing.T) {
	loc := time.UTC
	base := time.Date(2026, 12, 16, 10, 0, 0, 0, loc).Unix()

	hbs := []Heartbeat{
		{Time: float64(base), Project: "logsmith"},
		{Time: float64(base + 60), Project: "logsmith"},
		{Time: float64(base + 120), Project: "logsmith"},
		{Time: float64(base + 1200), Project: "logsmith"}, // 18 min gap, capped at 120
		{Time: float64(base + 1300), Project: "other"},
	}

	days := Durations(hbs, "logsmith", loc)
	if len(days) != 1 {
		t.Fatalf("days = %v", days)
	}
	if days[0].Seconds != 60+60+120 {
		t.Fatalf("seconds = %d, want 240", days[0].Seconds)
	}
	if days[0].Date != "2026-12-16" {
		t.Fatalf("date = %s", days[0].Date)
	}
}

func TestDurationsSplitsDays(t *testing.T) {
	loc := time.UTC
	d1 := time.Date(2026, 12, 15, 23, 59, 0, 0, loc).Unix()
	d2 := time.Date(2026, 12, 16, 0, 1, 0, 0, loc).Unix()

	days := Durations([]Heartbeat{
		{Time: float64(d1 - 30), Project: "p"},
		{Time: float64(d1), Project: "p"},
		{Time: float64(d2), Project: "p"},
		{Time: float64(d2 + 30), Project: "p"},
	}, "p", loc)

	if len(days) != 2 {
		t.Fatalf("days = %v", days)
	}
	if days[0].Date != "2026-12-16" || days[1].Date != "2026-12-15" {
		t.Fatalf("order wrong: %v", days)
	}
}

func TestHoursFormatting(t *testing.T) {
	cases := map[int]string{0: "0m", 90: "1m", 3600: "1h", 4800: "1h 20m", 36000: "10h"}
	for secs, want := range cases {
		if got := Hours(secs); got != want {
			t.Fatalf("Hours(%d) = %q, want %q", secs, got, want)
		}
	}
}
