package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/FBIopeningUPP/logsmith/internal/files"
)

func (m Model) filesView(height int) string {
	width := m.pathsPanelWidth()
	previewWidth := m.width - width - 2
	if previewWidth < 20 {
		previewWidth = 20
	}

	var rows []string
	if len(m.nodes) == 0 {
		rows = append(rows, styleDim.Render("no files"))
	}
	for i, n := range m.nodes {
		marker := "  "
		switch {
		case n.Staged:
			marker = styleGood.Render("+ ")
		case n.Changed:
			marker = styleGood.Render("M ")
		}
		journalMark := " "
		if n.InJournal {
			journalMark = styleAccent.Render("J")
		}
		name := n.Name
		if n.IsDir {
			name += "/"
		}
		line := journalMark + " " + marker + strings.Repeat("  ", n.Depth) + name
		if i == m.cursor[tabFiles] {
			rows = append(rows, styleSelected.Width(width).Render(truncateTo(line, width-1)))
		} else {
			rows = append(rows, truncateTo(line, width-1))
		}
	}

	list := stylePanel.Width(width).Height(height).Render(fitLines(rows, height, 0))

	preview := styleDim.Render("select a file")
	if len(m.nodes) > 0 {
		node := m.nodes[m.cursor[tabFiles]]
		head := styleTitle.Render(node.Path)
		body := files.Preview(m.root, node.Path, previewWidth)
		lines := append([]string{head, ""}, strings.Split(body, "\n")...)
		preview = fitLines(lines, height, m.previewScroll)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, list, preview)
}

func (m Model) updateFiles(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		m.status = "preview only for now"
	}
	return m, nil
}
