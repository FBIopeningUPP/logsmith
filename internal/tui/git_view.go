package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/FBIopeningUPP/logsmith/internal/gitx"
)

type gitRowKind int

const (
	rowStaged gitRowKind = iota
	rowUnstaged
	rowCommit
)

type gitRow struct {
	kind gitRowKind
	path string
	msg  string
}

func (m Model) gitRows() []gitRow {
	var rows []gitRow
	for _, c := range m.git.Staged {
		rows = append(rows, gitRow{kind: rowStaged, path: c.Path})
	}
	for _, c := range m.git.Unstaged {
		rows = append(rows, gitRow{kind: rowUnstaged, path: c.Path})
	}
	for _, c := range m.git.Log {
		rows = append(rows, gitRow{kind: rowCommit, msg: c.Hash + " " + c.Date + " " + c.Msg})
	}
	return rows
}

func (m Model) gitView(height int) string {
	width := m.pathsPanelWidth()
	previewWidth := m.width - width - 2
	if previewWidth < 20 {
		previewWidth = 20
	}

	var rows []string
	rows = append(rows, styleAccent.Render("Changes"))
	if len(m.git.Staged) == 0 && len(m.git.Unstaged) == 0 {
		rows = append(rows, styleDim.Render("  working tree clean"))
	}
	idx := 0
	for _, c := range m.git.Staged {
		line := " + " + c.Path
		if idx == m.cursor[tabGit] {
			rows = append(rows, styleSelected.Width(width).Render(truncateTo(line, width-1)))
		} else {
			rows = append(rows, styleGood.Render(truncateTo(line, width-1)))
		}
		idx++
	}
	for _, c := range m.git.Unstaged {
		line := " M " + c.Path
		if idx == m.cursor[tabGit] {
			rows = append(rows, styleSelected.Width(width).Render(truncateTo(line, width-1)))
		} else {
			rows = append(rows, truncateTo(line, width-1))
		}
		idx++
	}
	rows = append(rows, "", styleAccent.Render("Recent commits"))
	for _, c := range m.git.Log {
		line := " " + c.Hash + " " + c.Date + " " + c.Msg
		if idx == m.cursor[tabGit] {
			rows = append(rows, styleSelected.Width(width).Render(truncateTo(line, width-1)))
		} else {
			rows = append(rows, styleDim.Render(truncateTo(line, width-1)))
		}
		idx++
	}

	list := stylePanel.Width(width).Height(height).Render(fitLines(rows, height, 0))

	var detail []string
	row := m.selectedGitRow()
	switch {
	case row == nil:
		detail = append(detail, styleDim.Render("nothing selected"))
	case m.git.Branch != "":
		detail = append(detail, styleTitle.Render(m.git.Branch), "")
		if row.kind == rowCommit {
			hash, _, _ := strings.Cut(row.msg, " ")
			for _, line := range strings.Split(m.commitDiff(hash), "\n") {
				detail = append(detail, strings.SplitN(line, "\t", 2)[0])
			}
		} else {
			detail = append(detail, "path: "+row.path)
			if row.kind == rowStaged {
				detail = append(detail, "staged: yes")
			} else {
				detail = append(detail, "staged: no")
			}
		}
	}
	detail = append(detail, "", styleFooter.Render("s stage  u unstage  c commit  p push  z expand"))

	return lipgloss.JoinHorizontal(lipgloss.Top, list, fitLines(detail, height, 0))
}

// commitDiff reads a commit's patch once and keeps it for later frames.
func (m Model) commitDiff(hash string) string {
	if hash == "" {
		return ""
	}
	if d, ok := m.diffs[hash]; ok {
		return d
	}
	d, err := gitx.ShowCommit(m.root, hash, 400)
	if err != nil {
		d = err.Error()
	}
	m.diffs[hash] = d
	return d
}

func (m Model) selectedGitRow() *gitRow {
	rows := m.gitRows()
	i := m.cursor[tabGit]
	if i < 0 || i >= len(rows) {
		return nil
	}
	return &rows[i]
}

func (m Model) updateGit(key string) (tea.Model, tea.Cmd) {
	row := m.selectedGitRow()
	today := m.today()

	switch key {
	case "enter":
		if row != nil && row.kind == rowCommit {
			m.zoom = true
		}
		return m, nil

	case "s":
		if row == nil || row.kind == rowCommit {
			m.status = "select a changed path to stage"
			return m, nil
		}
		if err := gitx.Stage(m.root, row.path); err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.reload()
		m.status = "staged " + row.path
		return m, nil

	case "u":
		if row == nil || row.kind != rowStaged {
			m.status = "select a staged path to unstage"
			return m, nil
		}
		if err := gitx.Unstage(m.root, row.path); err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.reload()
		m.status = "unstaged " + row.path
		return m, nil

	case "c":
		msg := "journal: " + today
		commit := func(mm *Model) tea.Cmd {
			if len(mm.git.Staged) == 0 {
				mm.status = "nothing staged"
				return nil
			}
			if err := gitx.CommitStaged(mm.root, msg); err != nil {
				mm.status = err.Error()
				return nil
			}
			mm.reload()
			mm.status = "committed: " + msg
			return nil
		}
		if m.journal.TodayProblem(today) == "" {
			return m, commit(&m)
		}
		m.confirm = &prompt{
			question: "no entry for " + today + ". commit anyway?",
			yes:      commit,
		}
		return m, nil

	case "p":
		if m.git.Branch == "" {
			m.status = "not a git repo"
			return m, nil
		}
		if err := gitx.Push(m.root); err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.status = "pushed"
		return m, nil
	}
	return m, nil
}
