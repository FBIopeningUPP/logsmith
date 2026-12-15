package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/FBIopeningUPP/logsmith/internal/journal"
	"github.com/FBIopeningUPP/logsmith/internal/photo"
)

func (m Model) journalView(height int) string {
	entries := m.journal.Sorted()
	width := m.pathsPanelWidth()
	previewWidth := m.width - width - 2
	if previewWidth < 20 {
		previewWidth = 20
	}

	var rows []string
	if len(entries) == 0 {
		rows = append(rows, styleDim.Render("no entries yet"), "", styleDim.Render("press n for today"))
	}
	for i, e := range entries {
		mark := styleGood.Render("ok")
		if len(entryProblems(m.journal, e.Date)) > 0 {
			mark = styleWarn.Render("!")
		}
		line := e.Date + "  " + itoa(e.Words) + "w " + itoa(len(e.Photos)) + "p " + mark
		if i == m.cursor[tabJournal] {
			rows = append(rows, styleSelected.Width(width).Render(" "+truncateTo(line, width-2)))
		} else {
			rows = append(rows, " "+truncateTo(line, width-2))
		}
	}

	list := stylePanel.Width(width).Height(height).Render(fitLines(rows, height, 0))

	preview := styleDim.Render("select an entry")
	if len(entries) > 0 {
		e := entries[m.cursor[tabJournal]]
		preview = m.renderEntry(e, previewWidth, height)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, list, preview)
}

func (m Model) renderEntry(e journal.Entry, width, height int) string {
	var lines []string
	lines = append(lines, styleTitle.Render(e.Date+"  "+itoa(e.Words)+" words"))
	for _, p := range e.Photos {
		lines = append(lines, styleDim.Render("photo: "+p))
	}
	lines = append(lines, "")

	for _, s := range e.Sections {
		lines = append(lines, styleAccent.Render("### "+s.Name))
		for _, body := range s.Body {
			for _, wrapped := range wrap(body, width-2) {
				lines = append(lines, wrapped)
			}
		}
		lines = append(lines, "")
	}

	if probs := entryProblems(m.journal, e.Date); len(probs) > 0 {
		for _, p := range probs {
			lines = append(lines, styleWarn.Render("! "+p))
		}
	}

	return fitLines(lines, height, m.previewScroll)
}

func entryProblems(j *journal.Journal, date string) []string {
	var out []string
	for _, p := range j.Problems() {
		if p.Date == date {
			out = append(out, p.Message)
		}
	}
	return out
}

func (m Model) updateJournal(key string) (tea.Model, tea.Cmd) {
	entries := m.journal.Sorted()
	switch key {
	case "n":
		date, err := m.journal.AddEntry(nowFn())
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.reload()
		m.selectEntry(date)
		m.status = "added blank entry for " + date
		return m, nil

	case "e":
		if len(entries) == 0 {
			m.status = "nothing to edit yet"
			return m, nil
		}
		path := m.journal.Path
		cmd := editorCommand(path)
		return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
			return editorDoneMsg{err: err}
		})

	case "d":
		if len(entries) == 0 {
			m.status = "nothing to delete"
			return m, nil
		}
		date := entries[m.cursor[tabJournal]].Date
		m.confirm = &prompt{
			question: "delete entry " + date + "?",
			yes: func(mm *Model) tea.Cmd {
				if err := mm.journal.RemoveEntry(date); err != nil {
					mm.status = err.Error()
					return nil
				}
				mm.reload()
				mm.status = "deleted " + date
				return nil
			},
		}
		return m, nil

	case "p":
		if m.journal.Entry(m.today()) == nil {
			m.status = "press n for an entry today first"
			return m, nil
		}
		m.input = &input{
			prompt: "photo path: ",
			onEnter: func(mm *Model, value string) tea.Cmd {
				value = strings.TrimSpace(value)
				if value == "" {
					mm.status = "no path given"
					return nil
				}
				date := mm.today()
				ref, err := photo.Attach(mm.root, date, value)
				if err != nil {
					mm.status = "attach failed: " + err.Error()
					return nil
				}
				if err := mm.journal.AppendPhoto(date, ref); err != nil {
					mm.status = err.Error()
					return nil
				}
				mm.reload()
				mm.status = "attached " + ref
				return nil
			},
		}
		return m, nil

	case "c":
		probs := m.journal.Problems()
		if len(probs) == 0 {
			m.status = "checks passed"
			return m, nil
		}
		m.status = itoa(len(probs)) + " problem(s): " + probs[0].String()
		return m, nil
	}
	return m, nil
}

type editorDoneMsg struct{ err error }

func (m *Model) selectEntry(date string) {
	for i, e := range m.journal.Sorted() {
		if e.Date == date {
			m.cursor[tabJournal] = i
			return
		}
	}
}

// fitLines trims or pads lines to exactly height rows starting at scroll.
func fitLines(lines []string, height, scroll int) string {
	if scroll > len(lines) {
		scroll = len(lines)
	}
	if scroll < 0 {
		scroll = 0
	}
	visible := lines[scroll:]
	if len(visible) > height {
		visible = visible[:height]
	}
	for len(visible) < height {
		visible = append(visible, "")
	}
	return strings.Join(visible, "\n")
}

func truncateTo(s string, w int) string {
	if w <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	return string(r[:w])
}

// wrap breaks a paragraph into lines of at most w runes on word boundaries.
func wrap(s string, w int) []string {
	if w <= 0 {
		return []string{s}
	}
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		switch {
		case line == "":
			line = word
		case len([]rune(line))+1+len([]rune(word)) <= w:
			line += " " + word
		default:
			out = append(out, line)
			line = word
		}
	}
	out = append(out, line)
	return out
}
