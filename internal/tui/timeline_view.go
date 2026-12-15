package tui

import (
	"strconv"
	"strings"
	"time"

	"github.com/FBIopeningUPP/logsmith/internal/hours"
)

// timelineDays merges tracked days with journal days, newest first.
func (m Model) timelineDays() []string {
	seen := map[string]bool{}
	var dates []string

	for _, d := range m.hours.Days {
		if !seen[d.Date] {
			seen[d.Date] = true
			dates = append(dates, d.Date)
		}
	}
	for _, e := range m.journal.Entries {
		if e.Date == "" || seen[e.Date] {
			continue
		}
		seen[e.Date] = true
		dates = append(dates, e.Date)
	}
	if len(dates) == 0 {
		for i := 0; i < 14; i++ {
			d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
			dates = append(dates, d)
		}
	}

	for i := 0; i < len(dates); i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[j] > dates[i] {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}
	return dates
}

func (m Model) secondsOn(date string) int {
	for _, d := range m.hours.Days {
		if d.Date == date {
			return d.Seconds
		}
	}
	return 0
}

func (m Model) timelineView(height int) string {
	width := m.width - 2
	dates := m.timelineDays()

	var rows []string
	rows = append(rows, styleAccent.Render("Day            tracked            journal"))
	rows = append(rows, "")

	limit := height - 4
	for i, date := range dates {
		if limit > 0 && i >= limit+m.previewScroll {
			break
		}
		if i < m.previewScroll {
			continue
		}

		secs := m.secondsOn(date)
		entry := m.journal.Entry(date)
		mark := styleWarn.Render("none")
		if entry != nil {
			mark = styleGood.Render("ok")
		}

		bar := ""
		if secs > 0 {
			filled := secs / 600 // one block per 10 minutes
			if filled > 24 {
				filled = 24
			}
			bar = strings.Repeat("█", filled)
		}

		line := date + "  " + padRight(hours.Hours(secs), 8) + " " + padRight(bar, 24) + "  " + mark
		if i == m.cursor[tabTimeline] {
			rows = append(rows, styleSelected.Width(width).Render(" "+line))
		} else {
			rows = append(rows, " "+line)
		}
	}

	if m.hours.Err != nil {
		rows = append(rows, "", styleWarn.Render(" hackatime: "+m.hours.Err.Error()))
	} else {
		goal := strconv.FormatFloat(m.goal, 'f', -1, 64)
		rows = append(rows, "", styleDim.Render(" total "+hours.Hours(m.hours.Total)+" over "+itoa(len(m.hours.Days))+
			" day(s)  ·  today "+hours.Hours(m.hours.Today())+" of "+goal+"h"))
	}

	return fitLines(rows, height, 0)
}

func padRight(s string, w int) string {
	n := w - len([]rune(s))
	if n <= 0 {
		return s
	}
	return s + strings.Repeat(" ", n)
}
