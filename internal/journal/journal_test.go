package journal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sample = `# journal: my-drone

## 2026-12-16

### Did
Soldered the flight controller and flashed betaflight onto it, then checked the
motor order twice before the first spin up test on the bench.

### Learned
The ESC needs a separate ground reference or the signal floats.

### Next
Mount the props and run a tethered hover test.

![bench](journal/assets/2026-12-16-1.jpg)

## 2026-12-15

### Did
Cut the frame.

`

func write(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParse(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, sample)

	j, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if j.Title != "my-drone" {
		t.Fatalf("title = %q", j.Title)
	}
	if len(j.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(j.Entries))
	}
	e := j.Entry("2026-12-16")
	if e == nil {
		t.Fatal("missing 2026-12-16")
	}
	if len(e.Sections) != 3 {
		t.Fatalf("sections = %d, want 3", len(e.Sections))
	}
	if e.Words < 30 {
		t.Fatalf("words = %d, want >= 30", e.Words)
	}
	if len(e.Photos) != 1 || e.Photos[0] != "journal/assets/2026-12-16-1.jpg" {
		t.Fatalf("photos = %v", e.Photos)
	}
	sorted := j.Sorted()
	if sorted[0].Date != "2026-12-16" {
		t.Fatalf("newest first, got %s", sorted[0].Date)
	}
}

func TestAddAndRemoveEntry(t *testing.T) {
	dir := t.TempDir()
	j, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	date, err := j.AddEntry(day)
	if err != nil {
		t.Fatal(err)
	}
	if date != "2026-12-16" {
		t.Fatalf("date = %s", date)
	}
	if j.Entry(date) == nil {
		t.Fatal("entry not stored")
	}
	body, _ := os.ReadFile(j.Path)
	if !strings.HasPrefix(string(body), "# ") {
		t.Fatalf("missing title header: %q", string(body))
	}
	if strings.Count(string(body), "### Did") != 1 {
		t.Fatalf("template sections wrong: %q", string(body))
	}
	if _, err := j.AddEntry(day); err == nil {
		t.Fatal("adding the same day twice should fail")
	}
	if err := j.RemoveEntry(date); err != nil {
		t.Fatal(err)
	}
	if j.Entry(date) != nil {
		t.Fatal("entry still present after removal")
	}
}

func TestProblems(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, sample)
	j, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	msgs := map[string]bool{}
	for _, p := range j.Problems() {
		msgs[p.String()] = true
	}
	wantMissing := `2026-12-15: missing section "### Learned"`
	if !msgs[wantMissing] {
		t.Fatalf("want %q, got %v", wantMissing, msgs)
	}
	foundPhoto := false
	for m := range msgs {
		if strings.Contains(m, "photo missing") {
			foundPhoto = true
		}
	}
	if !foundPhoto {
		t.Fatalf("missing photo not flagged: %v", msgs)
	}
}

func TestCommentsDoNotCountAsWords(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "## 2026-12-16\n\n### Did\n<!-- write here -->\n\n")
	j, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := j.Entry("2026-12-16").Words; got != 0 {
		t.Fatalf("words = %d, want 0", got)
	}
}

func TestAppendPhoto(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, sample)
	j, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.AppendPhoto("2026-12-15", "journal/assets/2026-12-15-1.jpg"); err != nil {
		t.Fatal(err)
	}
	e := j.Entry("2026-12-15")
	if e == nil {
		t.Fatal("entry vanished")
	}
	if len(e.Photos) != 1 || e.Photos[0] != "journal/assets/2026-12-15-1.jpg" {
		t.Fatalf("photos = %v", e.Photos)
	}
	if err := j.AppendPhoto("2027-01-01", "x.jpg"); err == nil {
		t.Fatal("appending to a missing entry should fail")
	}
}
