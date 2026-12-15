// Package journal reads and writes JOURNAL.md, the plain markdown file that
// holds a project's build journal.
package journal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// FileName is the journal file at the repository root.
const FileName = "JOURNAL.md"

// Section is a "### Name" block inside an entry.
type Section struct {
	Name string
	Body []string
}

// Entry is one "## YYYY-MM-DD" block.
type Entry struct {
	Date     string
	Title    string
	Sections []Section
	Lines    []string
	Start    int
	End      int
	Words    int
	Photos   []string
}

// Journal is the parsed JOURNAL.md plus the raw lines it came from.
type Journal struct {
	Root    string
	Path    string
	Title   string
	Lines   []string
	Entries []Entry
}

var (
	dateRe  = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})\s*(.*)$`)
	photoRe = regexp.MustCompile(`!\[[^\]]*\]\(([^)]+)\)`)
)

// Path returns the journal path for a project root.
func Path(root string) string { return filepath.Join(root, FileName) }

// Load parses JOURNAL.md under root. A missing file is not an error: it
// returns an empty journal whose Path is ready to be written.
func Load(root string) (*Journal, error) {
	j := &Journal{Root: root, Path: Path(root), Title: filepath.Base(root)}

	b, err := os.ReadFile(j.Path)
	if errors.Is(err, os.ErrNotExist) {
		return j, nil
	}
	if err != nil {
		return nil, err
	}

	j.Lines = splitLines(string(b))
	j.parse()
	return j, nil
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines
}

func (j *Journal) parse() {
	var cur *Entry

	flush := func() {
		if cur == nil {
			return
		}
		cur.End = len(j.Lines)
		finalize(cur)
		j.Entries = append(j.Entries, *cur)
		cur = nil
	}

	for i, line := range j.Lines {
		switch {
		case strings.HasPrefix(line, "## "):
			flush()
			m := dateRe.FindStringSubmatch(strings.TrimSpace(line[3:]))
			e := Entry{Start: i}
			if m != nil {
				e.Date = m[1]
				e.Title = strings.TrimSpace(m[2])
			} else {
				e.Title = strings.TrimSpace(line[3:])
			}
			cur = &e
		case strings.HasPrefix(line, "# ") && j.Title == filepath.Base(j.Root) && len(j.Entries) == 0 && cur == nil:
			title := strings.TrimSpace(line[2:])
			title = strings.TrimPrefix(title, "journal:")
			j.Title = strings.TrimSpace(title)
		case strings.HasPrefix(line, "### ") && cur != nil:
			cur.Sections = append(cur.Sections, Section{Name: strings.TrimSpace(line[4:])})
		default:
			if cur == nil {
				continue
			}
			n := len(cur.Sections)
			if n == 0 {
				continue
			}
			cur.Sections[n-1].Body = append(cur.Sections[n-1].Body, line)
		}
	}
	flush()

	for i := range j.Entries {
		j.Entries[i].Lines = j.Lines[j.Entries[i].Start:j.Entries[i].End]
	}
}

func finalize(e *Entry) {
	words := 0
	for _, s := range e.Sections {
		for _, line := range s.Body {
			for _, m := range photoRe.FindAllStringSubmatch(line, -1) {
				e.Photos = append(e.Photos, m[1])
			}
			words += countWords(stripComments(line))
		}
	}
	e.Words = words
}

func stripComments(line string) string {
	for {
		start := strings.Index(line, "<!--")
		if start < 0 {
			return line
		}
		end := strings.Index(line[start:], "-->")
		if end < 0 {
			return line[:start]
		}
		line = line[:start] + line[start+end+3:]
	}
}

func countWords(line string) int {
	fields := strings.Fields(line)
	n := 0
	for _, f := range fields {
		if strings.Trim(f, "-*_`#>") == "" {
			continue
		}
		n++
	}
	return n
}

// Entry returns the entry for a date, or nil.
func (j *Journal) Entry(date string) *Entry {
	for i := range j.Entries {
		if j.Entries[i].Date == date {
			return &j.Entries[i]
		}
	}
	return nil
}

// Sorted returns entries newest first.
func (j *Journal) Sorted() []Entry {
	out := make([]Entry, len(j.Entries))
	copy(out, j.Entries)
	sort.SliceStable(out, func(a, b int) bool { return out[a].Date > out[b].Date })
	return out
}

// Template is the blank entry appended by "new entry". It contains no content:
// the person fills it in.
func Template(t time.Time) string {
	d := t.Format("2006-01-02")
	return fmt.Sprintf("## %s\n\n### Did\n\n### Learned\n\n### Next\n", d)
}

// AddEntry appends a blank entry for t and returns the date added.
func (j *Journal) AddEntry(t time.Time) (string, error) {
	date := t.Format("2006-01-02")
	if j.Entry(date) != nil {
		return date, fmt.Errorf("entry for %s already exists", date)
	}

	lines := append([]string{}, j.Lines...)
	if len(lines) == 0 {
		lines = []string{"# " + j.Title, ""}
	} else if lines[len(lines)-1] != "" {
		lines = append(lines, "")
	}
	lines = append(lines, splitLines(Template(t))...)

	if err := writeLines(j.Path, lines); err != nil {
		return date, err
	}
	return date, j.reload()
}

// RemoveEntry deletes the entry for date from the file.
func (j *Journal) RemoveEntry(date string) error {
	e := j.Entry(date)
	if e == nil {
		return fmt.Errorf("no entry for %s", date)
	}
	lines := append([]string{}, j.Lines[:e.Start]...)
	lines = append(lines, j.Lines[e.End:]...)
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if err := writeLines(j.Path, append(lines, "")); err != nil {
		return err
	}
	return j.reload()
}

func (j *Journal) reload() error {
	next, err := Load(j.Root)
	if err != nil {
		return err
	}
	*j = *next
	return nil
}

func writeLines(path string, lines []string) error {
	body := strings.Join(lines, "\n")
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return os.WriteFile(path, []byte(body), 0o644)
}

// Problems lists the journal-level issues worth showing in the header and the
// checks view. It never reports problems for entries other than the ones given.
func (j *Journal) Problems() []Problem { return j.problems() }
