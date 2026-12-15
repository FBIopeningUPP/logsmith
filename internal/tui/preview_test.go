package tui

import (
	"fmt"
	"os"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// TestPreviewFrames prints the three views for a repository. It is opt-in so a
// normal test run stays quiet:
//
//	LOGSMITH_PREVIEW=1 LOGSMITH_PREVIEW_ROOT=/path go test ./internal/tui -run PreviewFrames -v
func TestPreviewFrames(t *testing.T) {
	root := os.Getenv("LOGSMITH_PREVIEW_ROOT")
	if os.Getenv("LOGSMITH_PREVIEW") == "" || root == "" {
		t.Skip("set LOGSMITH_PREVIEW=1 and LOGSMITH_PREVIEW_ROOT")
	}
	nowFn = func() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC) }

	m := send(New(root), tea.WindowSizeMsg{Width: 100, Height: 24})
	fmt.Printf("\n=== menu ===\n%s\n", m.View())

	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})
	for _, k := range []rune{'1', '2', '3'} {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{k}})
		fmt.Printf("\n=== tab %c ===\n%s\n", k, m.View())
	}
}
