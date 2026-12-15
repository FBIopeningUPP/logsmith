// Package gitx runs the git binary for the operations logsmith needs. No
// library, no cgo: it reuses the user's own credentials and configuration.
package gitx

import (
	"bytes"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Status is a snapshot of the working tree.
type Status struct {
	Branch   string
	Staged   []Change
	Unstaged []Change
	Log      []Commit
	InRepo   bool
}

// Change is one path from `git status`.
type Change struct {
	Path   string
	Status string
}

// Commit is one line of `git log`.
type Commit struct {
	Hash string
	When time.Time
	Date string
	Msg  string
}

// Changed returns the number of paths that differ from HEAD, including
// untracked files, each path counted once.
func (s Status) Changed() int {
	seen := map[string]bool{}
	for _, c := range append(append([]Change{}, s.Staged...), s.Unstaged...) {
		seen[c.Path] = true
	}
	return len(seen)
}

// Paths maps every changed path to whether it is staged.
func (s Status) Paths() (staged, changed map[string]bool) {
	staged = map[string]bool{}
	changed = map[string]bool{}
	for _, c := range s.Staged {
		staged[c.Path] = true
		changed[c.Path] = true
	}
	for _, c := range s.Unstaged {
		changed[c.Path] = true
	}
	return staged, changed
}

func run(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return out.String(), &Error{msg}
	}
	return out.String(), nil
}

// Error is a git failure with git's own message.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

// Load reads status, branch and recent history.
func Load(root string) (Status, error) {
	var st Status

	if _, err := run(root, "rev-parse", "--is-inside-work-tree"); err != nil {
		return st, nil
	}
	st.InRepo = true

	if out, err := run(root, "status", "--porcelain=v1", "-z"); err == nil {
		st.Staged, st.Unstaged = parseStatus(out)
	}
	if out, err := run(root, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		st.Branch = strings.TrimSpace(out)
	}
	if st.Branch == "HEAD" {
		if out, err := run(root, "rev-parse", "--short", "HEAD"); err == nil {
			st.Branch = strings.TrimSpace(out)
		} else {
			st.Branch = "main"
		}
	}
	if out, err := run(root, "log", "--format=%h\x1f%cd\x1f%s", "--date=short", "-n", "10"); err == nil {
		st.Log = parseLog(out)
	}
	return st, nil
}

func parseStatus(out string) (staged, unstaged []Change) {
	entries := strings.Split(out, "\x00")
	for _, e := range entries {
		if len(e) < 4 {
			continue
		}
		code, path := e[:2], e[3:]
		if code[0] != ' ' && code[0] != '?' {
			staged = append(staged, Change{Path: path, Status: string(code[0])})
		}
		if code[1] != ' ' {
			unstaged = append(unstaged, Change{Path: path, Status: string(code[1])})
		}
	}
	return staged, unstaged
}

func parseLog(out string) []Commit {
	var commits []Commit
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		parts := strings.Split(line, "\x1f")
		if len(parts) < 3 {
			continue
		}
		c := Commit{Hash: parts[0], Date: parts[1], Msg: parts[2]}
		if t, err := time.Parse("2006-01-02", parts[1]); err == nil {
			c.When = t
		}
		commits = append(commits, c)
	}
	return commits
}

// Stage adds a path.
func Stage(root, path string) error {
	_, err := run(root, "add", "--", path)
	return err
}

// Unstage removes a path from the index.
func Unstage(root, path string) error {
	_, err := run(root, "restore", "--staged", "--", path)
	return err
}

// CommitStaged creates a commit with msg from the staged changes.
func CommitStaged(root, msg string) error {
	_, err := run(root, "commit", "-m", msg)
	return err
}

// Push pushes the current branch.
func Push(root string) error {
	_, err := run(root, "push")
	return err
}

// CommitDays returns the set of dates (YYYY-MM-DD) with at least one commit.
func CommitDays(root string) map[string]int {
	days := map[string]int{}
	out, err := run(root, "log", "--format=%cd", "--date=short")
	if err != nil {
		return days
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			days[line]++
		}
	}
	return days
}

// Review is used by tests and the header: the branch plus a short count.
func (s Status) Review() string {
	return s.Branch + " " + strconv.Itoa(s.Changed()) + " changed"
}

// ShowCommit returns a commit's message, changed files and patch, trimmed to
// maxLines so a huge commit cannot stall the view.
func ShowCommit(root, hash string, maxLines int) (string, error) {
	out, err := run(root, "show", "--no-color", "--stat", "--patch", hash)
	if err != nil {
		return "", err
	}
	lines := strings.Split(out, "\n")
	if maxLines > 0 && len(lines) > maxLines {
		lines = append(lines[:maxLines], "… truncated (git show "+hash+")")
	}
	return strings.Join(lines, "\n"), nil
}

// Init creates a repository at root.
func Init(root string) error {
	_, err := run(root, "init", "-q", ".")
	return err
}

// Clone clones url into dir, which must be empty or missing.
func Clone(url, dir string) error {
	cmd := exec.Command("git", "clone", "--quiet", url, dir)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return &Error{msg}
	}
	return nil
}
