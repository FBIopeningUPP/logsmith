// Package tui is the terminal interface: three views over one repository.
package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/FBIopeningUPP/logsmith/internal/config"
	"github.com/FBIopeningUPP/logsmith/internal/files"
	"github.com/FBIopeningUPP/logsmith/internal/gitx"
	"github.com/FBIopeningUPP/logsmith/internal/hours"
	"github.com/FBIopeningUPP/logsmith/internal/journal"
)

type screen int

const (
	screenMenu screen = iota
	screenApp
	screenStart
)

type tab int

const (
	tabJournal tab = iota
	tabFiles
	tabGit
	tabTimeline
	numTabs
)

var tabNames = [numTabs]string{"Journal", "Files", "Git", "Timeline"}

// Model is the whole app state.
type Model struct {
	root   string
	width  int
	height int

	screen   screen
	tab      tab
	menuAt   int
	zoom     bool
	startAt  int
	diffs    map[string]string
	journal  *journal.Journal
	git      gitx.Status
	nodes    []files.Node
	mentions map[string]bool

	cursor        [numTabs]int
	previewScroll int

	hours   hours.Stats
	goal    float64
	status  string
	confirm *prompt
	input   *input
	loadErr string
}

// input is a one-line prompt, used for paths the terminal cannot browse.
type input struct {
	prompt  string
	value   string
	onEnter func(*Model, string) tea.Cmd
}

type prompt struct {
	question string
	yes      func(*Model) tea.Cmd
}

// New builds a model for a repository root.
func New(root string) Model {
	m := Model{
		root: root, width: 100, height: 30, screen: screenMenu,
		mentions: map[string]bool{}, diffs: map[string]string{},
		goal: config.Load(root).GoalHours,
	}
	m.reload()
	if m.isBare() {
		m.screen = screenStart
	}
	return m
}

// isBare reports a directory with neither git nor a journal: nothing to open yet.
func (m Model) isBare() bool {
	return !m.git.InRepo && len(m.journal.Entries) == 0 && m.journal.Lines == nil
}

// Init implements tea.Model. Hours load in the background so a slow network
// never blocks the first frame.
func (m Model) Init() tea.Cmd { return m.loadHours() }

type hoursMsg hours.Stats

func (m Model) loadHours() tea.Cmd {
	root, project := m.root, filepath.Base(m.root)
	return func() tea.Msg { return hoursMsg(hours.Load(root, project, 14)) }
}

func waitForHours() tea.Cmd {
	return tea.Tick(60*time.Second, func(time.Time) tea.Msg { return refreshHoursMsg{} })
}

type refreshHoursMsg struct{}

func (m *Model) reload() {
	if j, err := journal.Load(m.root); err != nil {
		m.loadErr = err.Error()
	} else {
		m.journal = j
		m.loadErr = ""
		m.mentions = mentionedPaths(j)
	}
	if st, err := gitx.Load(m.root); err == nil {
		m.git = st
	}
	staged, changed := m.git.Paths()
	inJournal := map[string]bool{}
	for _, e := range m.journal.Entries {
		for _, ref := range e.Photos {
			inJournal[filepath.Clean(filepath.FromSlash(ref))] = true
		}
	}
	for p := range m.mentions {
		inJournal[p] = true
	}
	if nodes, err := files.Tree(m.root, staged, changed, inJournal); err == nil {
		m.nodes = nodes
	}
	m.clamp()
}

func mentionedPaths(j *journal.Journal) map[string]bool {
	out := map[string]bool{}
	if j == nil {
		return out
	}
	for _, e := range j.Entries {
		for _, line := range e.Lines {
			for _, field := range strings.Fields(line) {
				field = strings.Trim(field, "`'\"()[],:;")
				if strings.Contains(field, "/") && !strings.HasPrefix(field, "http") {
					out[filepath.Clean(filepath.FromSlash(field))] = true
				}
			}
		}
	}
	return out
}

func (m *Model) clamp() {
	if n := len(m.journal.Sorted()); m.cursor[tabJournal] >= n {
		m.cursor[tabJournal] = max(0, n-1)
	}
	if n := len(m.nodes); m.cursor[tabFiles] >= n {
		m.cursor[tabFiles] = max(0, n-1)
	}
	if n := len(m.gitRows()); m.cursor[tabGit] >= n {
		m.cursor[tabGit] = max(0, n-1)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case hoursMsg:
		m.hours = hours.Stats(msg)
		return m, waitForHours()

	case refreshHoursMsg:
		return m, m.loadHours()

	case rootMsg:
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		m.root = msg.root
		m.diffs = map[string]string{}
		m.reload()
		m.screen = screenMenu
		m.tab = tabJournal
		m.status = "opened " + msg.root
		return m, nil

	case editorDoneMsg:
		m.reload()
		if msg.err != nil {
			m.status = "editor: " + msg.err.Error()
		} else {
			m.status = "journal reloaded"
		}
		return m, nil

	case tea.KeyMsg:
		key := msg.String()

		if m.input != nil {
			switch key {
			case "esc", "ctrl+c":
				m.input = nil
				m.status = "cancelled"
			case "enter":
				in := m.input
				m.input = nil
				if in.onEnter != nil {
					return m, in.onEnter(&m, in.value)
				}
			case "backspace":
				if v := m.input.value; len(v) > 0 {
					m.input.value = v[:len(v)-1]
				}
			default:
				if len(msg.Runes) > 0 {
					m.input.value += string(msg.Runes)
				}
			}
			return m, nil
		}

		if m.confirm != nil {
			switch key {
			case "y", "Y", "enter":
				p := m.confirm
				m.confirm = nil
				if p.yes != nil {
					return m, p.yes(&m)
				}
				return m, nil
			case "n", "N", "esc", "q":
				m.confirm = nil
				m.status = "cancelled"
				return m, nil
			}
			return m, nil
		}

		if m.screen == screenStart {
			return m.updateStart(key)
		}
		if m.screen == screenMenu {
			return m.updateMenu(key)
		}

		switch key {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc":
			if m.zoom {
				m.zoom = false
				return m, nil
			}
			m.screen = screenMenu
			m.status = ""
			return m, nil
		case "z":
			m.zoom = !m.zoom
			return m, nil
		case "1":
			m.tab = tabJournal
			m.previewScroll = 0
			return m, nil
		case "2":
			m.tab = tabFiles
			m.previewScroll = 0
			return m, nil
		case "3":
			m.tab = tabGit
			m.previewScroll = 0
			return m, nil
		case "4":
			m.tab = tabTimeline
			m.previewScroll = 0
			return m, nil
		case "tab":
			m.tab = (m.tab + 1) % numTabs
			m.previewScroll = 0
			return m, nil
		case "shift+tab":
			m.tab = (m.tab + numTabs - 1) % numTabs
			m.previewScroll = 0
			return m, nil
		case "j", "down":
			m.moveCursor(1)
			return m, nil
		case "k", "up":
			m.moveCursor(-1)
			return m, nil
		case "ctrl+d", "pgdown":
			m.previewScroll++
			return m, nil
		case "ctrl+u", "pgup":
			if m.previewScroll > 0 {
				m.previewScroll--
			}
			return m, nil
		case "r":
			m.reload()
			m.status = "reloaded"
			return m, nil
		}

		switch m.tab {
		case tabJournal:
			return m.updateJournal(key)
		case tabFiles:
			return m.updateFiles(key)
		case tabGit:
			return m.updateGit(key)
		}
	}
	return m, nil
}

func (m *Model) moveCursor(delta int) {
	limit := 0
	switch m.tab {
	case tabJournal:
		limit = len(m.journal.Sorted())
	case tabFiles:
		limit = len(m.nodes)
	case tabGit:
		limit = len(m.gitRows())
	case tabTimeline:
		limit = len(m.timelineDays())
	}
	if limit == 0 {
		return
	}
	m.cursor[m.tab] += delta
	if m.cursor[m.tab] < 0 {
		m.cursor[m.tab] = 0
	}
	if m.cursor[m.tab] >= limit {
		m.cursor[m.tab] = limit - 1
	}
	m.previewScroll = 0
}

var nowFn = time.Now

func (m Model) today() string { return nowFn().Format("2006-01-02") }

func (m Model) entryState() (string, lipgloss.Style) {
	if m.journal.Entry(m.today()) == nil {
		return "entry: missing", styleWarn
	}
	if len(m.journal.Problems()) > 0 {
		return "entry: needs work", styleWarn
	}
	return "entry: ok", styleGood
}

// View implements tea.Model.
func (m Model) View() string {
	if m.width < 40 || m.height < 10 {
		return "terminal too small"
	}

	if m.screen == screenStart {
		return m.startView()
	}
	if m.screen == screenMenu {
		return m.menuView()
	}

	head := m.header()

	if m.zoom {
		bodyHeight := m.height - 2
		if bodyHeight < 3 {
			bodyHeight = 3
		}
		var body string
		switch m.tab {
		case tabJournal:
			body = m.journalView(bodyHeight)
		case tabFiles:
			body = m.filesView(bodyHeight)
		case tabGit:
			body = m.gitView(bodyHeight)
		case tabTimeline:
			body = m.timelineView(bodyHeight)
		}
		return lipgloss.JoinVertical(lipgloss.Left, head, body,
			styleFooter.Render(" z back   q quit"))
	}
	tabs := m.tabBar()

	bodyHeight := m.height - 4
	if bodyHeight < 3 {
		bodyHeight = 3
	}

	var body string
	switch m.tab {
	case tabJournal:
		body = m.journalView(bodyHeight)
	case tabFiles:
		body = m.filesView(bodyHeight)
	case tabGit:
		body = m.gitView(bodyHeight)
	case tabTimeline:
		body = m.timelineView(bodyHeight)
	}

	footer := styleFooter.Render(m.footerKeys())
	if m.input != nil {
		footer = styleAccent.Render(" " + m.input.prompt + m.input.value + "▏")
	} else if m.confirm != nil {
		footer = styleWarn.Render(" " + m.confirm.question + "  [y]es  [n]o")
	} else if m.status != "" {
		footer = styleFooter.Render(" " + m.status)
	}

	return lipgloss.JoinVertical(lipgloss.Left, head, tabs, body, footer)
}

func (m Model) header() string {
	state, style := m.entryState()
	parts := []string{
		styleTitle.Render("logsmith"),
		styleHeader.Render(m.journal.Title),
		styleDim.Render(branchOrUnknown(m.git)),
		styleDim.Render(itoa(m.git.Changed()) + " changed"),
	}
	if tracked, ok := m.hoursLabel(); ok {
		parts = append(parts, tracked)
	}
	parts = append(parts, style.Render(state))
	return " " + strings.Join(parts, styleDim.Render("  "))
}

// hoursLabel renders "● 1h 20m / 10h" once Hackatime answers.
func (m Model) hoursLabel() (string, bool) {
	if m.hours.Err != nil || m.hours.Days == nil {
		return "", false
	}
	now := hours.Hours(m.hours.Today())
	goal := strconv.FormatFloat(m.goal, 'f', -1, 64) + "h"
	style := styleGood
	if float64(m.hours.Today())/3600 >= m.goal {
		style = styleAccent
	}
	return style.Render("● " + now + " / " + goal), true
}

func branchOrUnknown(st gitx.Status) string {
	if !st.InRepo {
		return "not a git repo"
	}
	if st.Branch == "" {
		return "detached"
	}
	return st.Branch
}

func (m Model) tabBar() string {
	var out []string
	for i, name := range tabNames {
		label := "[" + itoa(i+1) + " " + name + "]"
		if tab(i) == m.tab {
			out = append(out, styleTabActive.Render(label))
		} else {
			out = append(out, styleTabInactive.Render(label))
		}
	}
	return strings.Join(out, "")
}

func (m Model) footerKeys() string {
	common := "j/k move  1-3 view  r reload  q quit"
	switch m.tab {
	case tabJournal:
		return "n new entry  e edit  p photo  d delete  c check  " + common
	case tabFiles:
		return "ctrl+d/u scroll  " + common
	case tabGit:
		return "s stage  u unstage  c commit  p push  " + common
	case tabTimeline:
		return "j/k browse  " + common
	}
	return common
}

func (m Model) pathsPanelWidth() int {
	w := m.width * 40 / 100
	if w < 24 {
		w = 24
	}
	if w > 60 {
		w = 60
	}
	return w
}

// editorCommand resolves the editor to open JOURNAL.md with.
func editorCommand(path string) *exec.Cmd {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	fields := strings.Fields(editor)
	if len(fields) == 0 {
		fields = []string{"vi"}
	}
	args := append(fields[1:], path)
	return exec.Command(fields[0], args...)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// rootMsg carries a project the start screen opened.
type rootMsg struct {
	root string
	err  error
}
