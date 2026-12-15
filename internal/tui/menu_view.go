package tui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/FBIopeningUPP/logsmith/internal/hours"
)

// menuCards is the order the cards are laid out: 0 is the tall left card.
var menuCards = []struct {
	title string
	tab   tab
}{
	{"Files", tabFiles},
	{"Journal", tabJournal},
	{"Timeline", tabTimeline},
	{"Git", tabGit},
}

func (m Model) menuView() string {
	head := " " + styleTitle.Render("logsmith") + styleDim.Render("  "+m.journal.Title+"  "+branchOrUnknown(m.git))
	hint := styleFooter.Render(" ←↑↓→ / tab select   enter open   1-3 jump   q quit")

	w := m.width
	h := m.height - 2
	if h < 6 {
		h = 6
	}

	leftOuter := w * 52 / 100
	if leftOuter < 20 {
		leftOuter = 20
	}
	rightOuter := w - leftOuter - 1
	if rightOuter < 16 {
		rightOuter = 16
	}

	cardH := (h - 2) / 3
	if cardH < 4 {
		cardH = 4
	}

	left := m.card(0, leftOuter, h)
	right := lipgloss.JoinVertical(lipgloss.Left,
		m.card(1, rightOuter, cardH), "",
		m.card(2, rightOuter, cardH), "",
		m.card(3, rightOuter, h-2*cardH-2))
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)

	if strings.Count(body, "\n")+1 > h+1 {
		body = fitLines(strings.Split(body, "\n"), h+1, 0)
	}

	return lipgloss.JoinVertical(lipgloss.Left, head, body, hint)
}

// card renders one menu card with its title centred.
func (m Model) card(index, outerW, outerH int) string {
	card := menuCards[index]
	active := m.menuAt == index

	innerW := outerW - 2
	innerH := outerH - 2
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}

	label := styleCardTitle(active).Render(card.title)
	detail := styleDim.Render(m.cardDetail(card.tab))
	content := lipgloss.Place(innerW, innerH, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center, label, "", detail))

	return styleCard(innerW, innerH, active).Render(content)
}

// cardDetail is the one-line status under a card title.
func (m Model) cardDetail(t tab) string {
	switch t {
	case tabJournal:
		if n := len(m.journal.Entries); n > 0 {
			return plural(n, "entry", "entries")
		}
		return "no entries yet"
	case tabFiles:
		return itoa(len(m.nodes)) + " files · " + itoa(m.git.Changed()) + " changed"
	case tabGit:
		if !m.git.InRepo {
			return "not a git repo"
		}
		return branchOrUnknown(m.git) + " · " + plural(len(m.git.Log), "commit", "commits")
	case tabTimeline:
		if m.hours.Err != nil {
			return "hackatime unavailable"
		}
		return hoursLabelShort(m)
	}
	return ""
}

func hoursLabelShort(m Model) string {
	goal := strconv.FormatFloat(m.goal, 'f', -1, 64) + "h"
	return hours.Hours(m.hours.Today()) + " / " + goal
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return itoa(n) + " " + many
}

func (m Model) updateMenu(key string) (tea.Model, tea.Cmd) {
	open := func(t tab) (tea.Model, tea.Cmd) {
		m.tab = t
		m.screen = screenApp
		m.previewScroll = 0
		return m, nil
	}

	switch key {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "tab", "right", "l", "down", "j":
		m.menuAt = (m.menuAt + 1) % len(menuCards)
	case "shift+tab", "left", "h", "up", "k":
		m.menuAt = (m.menuAt + len(menuCards) - 1) % len(menuCards)
	case "enter", " ":
		return open(menuCards[m.menuAt].tab)
	case "1":
		return open(tabJournal)
	case "2":
		return open(tabFiles)
	case "3":
		return open(tabGit)
	case "4":
		return open(tabTimeline)
	}
	return m, nil
}
