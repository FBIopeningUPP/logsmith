package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/FBIopeningUPP/logsmith/internal/gitx"
	"github.com/FBIopeningUPP/logsmith/internal/journal"
)

var startOptions = []struct {
	label string
	hint  string
}{
	{"Open existing project", "a folder that already has git or JOURNAL.md"},
	{"Create new project", "new folder, git init, empty journal"},
	{"Clone from a git URL", "git clone, then open it"},
}

func (m Model) startView() string {
	head := " " + styleTitle.Render("logsmith") + styleDim.Render("  no project in "+m.root)
	hint := styleFooter.Render(" j/k select   enter choose   q quit")

	var rows []string
	rows = append(rows, "", styleDim.Render("  nothing to open here yet"), "")

	for i, opt := range startOptions {
		label := "  " + opt.label
		if i == m.startAt {
			rows = append(rows, styleSelected.Render(" "+label+" "))
			rows = append(rows, styleDim.Render("    "+opt.hint))
		} else {
			rows = append(rows, label)
			rows = append(rows, styleDim.Render("    "+opt.hint))
		}
		rows = append(rows, "")
	}

	boxW := 56
	if boxW > m.width-4 {
		boxW = m.width - 4
	}
	inner := lipgloss.NewStyle().Width(boxW - 2).Render(strings.Join(rows, "\n"))
	card := styleCard(boxW-2, len(rows)+1, true).Render(inner)

	body := lipgloss.Place(m.width, m.height-2, lipgloss.Center, lipgloss.Center, card)
	return lipgloss.JoinVertical(lipgloss.Left, head, body, hint)
}

func (m Model) updateStart(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "j", "down", "tab":
		m.startAt = (m.startAt + 1) % len(startOptions)
	case "k", "up", "shift+tab":
		m.startAt = (m.startAt + len(startOptions) - 1) % len(startOptions)
	case "enter", " ":
		return m.chooseStart(startOptions[m.startAt].label)
	}
	return m, nil
}

func (m Model) chooseStart(label string) (tea.Model, tea.Cmd) {
	switch label {
	case "Open existing project":
		m.input = &input{
			prompt: "folder path: ",
			onEnter: func(mm *Model, value string) tea.Cmd {
				return openExisting(mm, value)
			},
		}
	case "Create new project":
		m.input = &input{
			prompt: "new folder path: ",
			onEnter: func(mm *Model, value string) tea.Cmd {
				return createProject(mm, value)
			},
		}
	case "Clone from a git URL":
		m.input = &input{
			prompt: "git url: ",
			onEnter: func(mm *Model, value string) tea.Cmd {
				return cloneProject(mm, value)
			},
		}
	}
	return m, nil
}

func expandPath(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, value[2:])
		}
	}
	return value
}

func openExisting(m *Model, value string) tea.Cmd {
	path := expandPath(value)
	if path == "" {
		m.status = "no path given"
		return nil
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		m.status = "not a folder: " + path
		return nil
	}
	hasGit := false
	if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
		hasGit = true
	}
	hasJournal := false
	if _, err := os.Stat(journal.Path(path)); err == nil {
		hasJournal = true
	}
	if !hasGit && !hasJournal {
		m.status = "no git repo or JOURNAL.md in " + path
		return nil
	}
	abs, _ := filepath.Abs(path)
	return func() tea.Msg { return rootMsg{root: abs} }
}

func createProject(m *Model, value string) tea.Cmd {
	path := expandPath(value)
	if path == "" {
		m.status = "no path given"
		return nil
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		m.status = err.Error()
		return nil
	}
	if err := gitx.Init(path); err != nil {
		m.status = "git init: " + err.Error()
		return nil
	}
	header := "# " + filepath.Base(path) + "\n"
	if _, err := os.Stat(journal.Path(path)); err != nil {
		if err := os.WriteFile(journal.Path(path), []byte(header), 0o644); err != nil {
			m.status = err.Error()
			return nil
		}
	}
	abs, _ := filepath.Abs(path)
	return func() tea.Msg { return rootMsg{root: abs} }
}

func cloneProject(m *Model, value string) tea.Cmd {
	url := strings.TrimSpace(value)
	if url == "" {
		m.status = "no url given"
		return nil
	}
	name := filepath.Base(strings.TrimSuffix(url, ".git"))
	name = strings.TrimSuffix(name, "/")
	if name == "" || name == "." {
		m.status = fmt.Sprintf("cannot work out a folder name from %q", url)
		return nil
	}
	if _, err := os.Stat(name); err == nil {
		m.status = "folder already exists: " + name
		return nil
	}

	root, _ := os.Getwd()
	return func() tea.Msg {
		if err := gitx.Clone(url, filepath.Join(root, name)); err != nil {
			return rootMsg{err: fmt.Errorf("clone failed: %w", err)}
		}
		return rootMsg{root: filepath.Join(root, name)}
	}
}
