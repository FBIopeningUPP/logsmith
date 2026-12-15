package journal

import (
	"fmt"
	"path/filepath"
)

// AppendPhoto records a photo link at the end of the entry for date.
func (j *Journal) AppendPhoto(date, ref string) error {
	e := j.Entry(date)
	if e == nil {
		return fmt.Errorf("no entry for %s", date)
	}

	lines := append([]string{}, j.Lines[:e.End]...)
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("![%s](%s)", filepath.Base(ref), ref))
	lines = append(lines, j.Lines[e.End:]...)

	if err := writeLines(j.Path, lines); err != nil {
		return err
	}
	return j.reload()
}
