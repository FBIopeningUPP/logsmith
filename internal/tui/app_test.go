package tui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	body := `# journal: demo

## 2026-12-16

### Did
Built the frame and drilled the motor mounts, then test fit everything twice.

### Learned
Aluminium flexes more than expected when the arms are this thin.

### Next
Print the camera mount.

`
	if err := os.WriteFile(filepath.Join(dir, "JOURNAL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func send(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

// atApp skips the menu, for tests about the tab views.
func atApp(m Model) Model {
	m.screen = screenApp
	return m
}

func fixedNow() time.Time {
	return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
}

func TestViewShowsHeaderAndTabs(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	m := atApp(send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30}))
	view := m.View()

	for _, want := range []string{"logsmith", "demo", "[1 Journal]", "[2 Files]", "[3 Git]", "entry: ok"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestNewEntryWritesTemplate(t *testing.T) {
	nowFn = fixedNow
	dir := t.TempDir()

	m := atApp(send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30}))
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})

	body, err := os.ReadFile(filepath.Join(dir, "JOURNAL.md"))
	if err != nil {
		t.Fatalf("journal not written: %v", err)
	}
	got := string(body)
	if !strings.Contains(got, "## 2026-12-16") || !strings.Contains(got, "### Did") {
		t.Fatalf("template missing:\n%s", got)
	}
}

func TestFilesTabListsTree(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	m := atApp(send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30}))
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})

	view := m.View()
	if !strings.Contains(view, "JOURNAL.md") || !strings.Contains(view, "main.go") {
		t.Fatalf("tree missing files:\n%s", view)
	}
}

func TestCommitGuardAsksWhenNoEntryToday(t *testing.T) {
	nowFn = func() time.Time { return time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC) }
	dir := fixture(t)

	m := New(dir)
	m = send(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})

	if m.confirm == nil {
		t.Fatal("expected the no-entry commit guard to ask")
	}
	if !strings.Contains(m.View(), "commit anyway") {
		t.Fatalf("guard question not shown:\n%s", m.View())
	}
}

func TestDeleteAsksFirst(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	m := atApp(send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30}))
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})

	mm := m
	if mm.confirm == nil {
		t.Fatal("delete should ask for confirmation")
	}
	if mm.journal.Entry("2026-12-16") == nil {
		t.Fatal("entry removed before confirmation")
	}

	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if m.journal.Entry("2026-12-16") != nil {
		t.Fatal("entry not removed after confirming")
	}
}

func TestPhotoAttachFlow(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	// a real png to attach
	img := image.NewRGBA(image.Rect(0, 0, 60, 30))
	src := filepath.Join(dir, "shot.png")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()

	m := atApp(send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30}))
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if m.input == nil {
		t.Fatal("p should open the photo prompt")
	}
	for _, r := range src {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})

	if m.input != nil {
		t.Fatal("prompt should close after enter")
	}
	entry := m.journal.Entry("2026-12-16")
	if entry == nil || len(entry.Photos) != 1 {
		t.Fatalf("photo not recorded: %+v", entry)
	}
	attached := filepath.Join(dir, filepath.FromSlash(entry.Photos[0]))
	if _, err := os.Stat(attached); err != nil {
		t.Fatalf("attached file missing: %v", err)
	}
}

func TestPhotoPromptNeedsEntryToday(t *testing.T) {
	nowFn = func() time.Time { return time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC) }
	dir := fixture(t)

	m := atApp(send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30}))
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if m.input != nil {
		t.Fatal("no entry today should not open the prompt")
	}
	if !strings.Contains(m.status, "press n") {
		t.Fatalf("status = %q", m.status)
	}
}

func TestMenuShowsThreeCards(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	m := send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30})
	view := m.View()

	for _, want := range []string{"Files", "Journal", "Git"} {
		if !strings.Contains(view, want) {
			t.Fatalf("menu missing %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, "1 entry") {
		t.Fatalf("journal card should show entry count:\n%s", view)
	}
}

func TestMenuEnterOpensSelectedCard(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	m := send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30})
	if m.menuAt != 0 {
		t.Fatalf("menu should start on the first card")
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.screen != screenApp || m.tab != tabFiles {
		t.Fatalf("enter opened screen=%v tab=%v", m.screen, m.tab)
	}

	m = send(m, tea.KeyMsg{Type: tea.KeyEscape})
	if m.screen != screenMenu {
		t.Fatal("esc should return to the menu")
	}
}

func TestMenuArrowMovesSelection(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	m := send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30})
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if m.menuAt != 1 {
		t.Fatalf("menuAt = %d, want 1", m.menuAt)
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if m.menuAt != 0 {
		t.Fatalf("menuAt = %d, want 0", m.menuAt)
	}
}

func sendCmd(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func TestBareDirectoryShowsStartScreen(t *testing.T) {
	dir := t.TempDir()
	m := send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30})

	if m.screen != screenStart {
		t.Fatalf("screen = %v, want start", m.screen)
	}
	view := m.View()
	for _, want := range []string{"Open existing project", "Create new project", "Clone from a git URL"} {
		if !strings.Contains(view, want) {
			t.Fatalf("start screen missing %q:\n%s", want, view)
		}
	}
}

func TestCreateProjectFromStartScreen(t *testing.T) {
	base := t.TempDir()
	m := send(New(base), tea.WindowSizeMsg{Width: 100, Height: 30})

	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m, _ = sendCmd(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.input == nil {
		t.Fatal("create should ask for a folder")
	}

	target := filepath.Join(base, "drone")
	for _, r := range target {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m, cmd := sendCmd(m, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("create should return a command")
	}
	m = send(m, cmd())

	if m.screen != screenMenu {
		t.Fatalf("screen = %v, want menu after create", m.screen)
	}
	if _, err := os.Stat(filepath.Join(target, ".git")); err != nil {
		t.Fatalf("git init missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "JOURNAL.md")); err != nil {
		t.Fatalf("journal missing: %v", err)
	}
	if m.root != target {
		t.Fatalf("root = %q, want %q", m.root, target)
	}
}

func TestZoomToggles(t *testing.T) {
	nowFn = fixedNow
	dir := fixture(t)

	m := atApp(send(New(dir), tea.WindowSizeMsg{Width: 100, Height: 30}))
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	if !m.zoom {
		t.Fatal("z should expand the view")
	}
	if strings.Contains(m.View(), "[2 Files]") {
		t.Fatal("zoomed view should hide the tab bar")
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyEscape})
	if m.zoom {
		t.Fatal("esc should leave zoom")
	}
}
