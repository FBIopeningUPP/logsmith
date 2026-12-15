// Package files walks a project tree for the files view and renders previews.
package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// Skip lists directory names the tree never descends into.
var Skip = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "target": true,
	"dist": true, "build": true, ".venv": true, "__pycache__": true,
}

// Node is one row in the files tree.
type Node struct {
	Path      string // slash-separated, relative to root
	Name      string
	IsDir     bool
	Depth     int
	Changed   bool
	Staged    bool
	InJournal bool
}

// Tree returns a depth-first list of files under root, directories first.
func Tree(root string, staged, changed, inJournal map[string]bool) ([]Node, error) {
	var nodes []Node

	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			if errors.Is(err, fs.ErrPermission) {
				return nil
			}
			return err
		}
		sort.Slice(entries, func(a, b int) bool {
			if entries[a].IsDir() != entries[b].IsDir() {
				return entries[a].IsDir()
			}
			return entries[a].Name() < entries[b].Name()
		})

		for _, e := range entries {
			name := e.Name()
			if e.IsDir() && Skip[name] {
				continue
			}
			rel, err := filepath.Rel(root, filepath.Join(dir, name))
			if err != nil {
				continue
			}
			rel = filepath.ToSlash(rel)

			node := Node{
				Path:      rel,
				Name:      name,
				IsDir:     e.IsDir(),
				Depth:     depth,
				Changed:   changed[rel],
				Staged:    staged[rel],
				InJournal: inJournal[rel],
			}
			nodes = append(nodes, node)

			if e.IsDir() {
				if err := walk(filepath.Join(dir, name), depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if err := walk(root, 0); err != nil {
		return nil, err
	}
	return nodes, nil
}

// MaxPreviewBytes caps how much of a file is read for the preview.
const MaxPreviewBytes = 96 << 10

// MaxPreviewLines caps the preview body length.
const MaxPreviewLines = 200

// Preview returns a text rendering of a file, or a one-line note for binary
// files. It never fails on unreadable content.
func Preview(root, rel string, width int) string {
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil {
		return "cannot read: " + err.Error()
	}
	if info.IsDir() {
		return "(directory)"
	}

	ext := strings.ToLower(filepath.Ext(rel))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".heic", ".bmp":
		return "(image, " + humanSize(info.Size()) + ") preview comes with the photo pipeline"
	case ".stl":
		return "(STL mesh, " + humanSize(info.Size()) + ") inspector comes later"
	case ".kicad_pcb", ".kicad_sch":
		return "(KiCad file, " + humanSize(info.Size()) + ") inspector comes later"
	case ".gcode", ".gco", ".nc":
		return "(G-code, " + humanSize(info.Size()) + ") inspector comes later"
	}

	f, err := os.Open(full)
	if err != nil {
		return "cannot read: " + err.Error()
	}
	defer f.Close()

	buf := make([]byte, MaxPreviewBytes)
	n, _ := f.Read(buf)
	buf = buf[:n]
	if !utf8.Valid(buf) {
		return "(binary, " + humanSize(info.Size()) + ")"
	}

	lines := strings.Split(string(buf), "\n")
	if len(lines) > MaxPreviewLines {
		lines = append(lines[:MaxPreviewLines], "… truncated")
	}

	for i, line := range lines {
		lines[i] = expandTabs(line)
		if width > 0 && len(lines[i]) > width {
			lines[i] = truncate(lines[i], width)
		}
	}
	out := strings.Join(lines, "\n")
	if out == "" {
		out = "(empty file)"
	}
	return out
}

func expandTabs(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\t' {
			out = append(out, ' ', ' ', ' ', ' ')
			continue
		}
		out = append(out, s[i])
	}
	return string(out)
}

func truncate(s string, w int) string {
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	return string(r[:w])
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return itoa(n) + " B"
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return itoa(n/div) + " " + string("KMGT"[exp]) + "B"
}

// itoa avoids pulling fmt into the hot path for the tree.
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
