package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitInit(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{
		{"init", "-q", "."},
		{"add", "-A"},
		{"-c", "user.email=test@example.com", "-c", "user.name=test", "commit", "-qm", "init"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

func TestLoadReportsBranchAndChanges(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitInit(t, dir)

	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !st.InRepo {
		t.Fatal("expected a repo")
	}
	if st.Changed() != 0 {
		t.Fatalf("clean tree changed = %d", st.Changed())
	}

	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, _ = Load(dir)
	if got := st.Changed(); got != 2 {
		t.Fatalf("changed = %d, want 2", got)
	}

	if err := Stage(dir, "a.txt"); err != nil {
		t.Fatal(err)
	}
	st, _ = Load(dir)
	staged, _ := st.Paths()
	if !staged["a.txt"] {
		t.Fatalf("a.txt not staged: %v", staged)
	}

	if err := CommitStaged(dir, "journal: test"); err != nil {
		t.Fatal(err)
	}
	st, _ = Load(dir)
	if len(st.Log) == 0 || st.Log[0].Msg != "journal: test" {
		t.Fatalf("commit missing from log: %+v", st.Log)
	}
}

func TestLoadOutsideRepo(t *testing.T) {
	st, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if st.InRepo {
		t.Fatal("temp dir should not be a repo")
	}
	if st.Changed() != 0 {
		t.Fatalf("changed = %d", st.Changed())
	}
}

func TestShowCommitIncludesPatch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitInit(t, dir)

	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Log) == 0 {
		t.Fatal("no commits")
	}
	out, err := ShowCommit(dir, st.Log[0].Hash, 100)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "journal: test") && !strings.Contains(out, "init") {
		t.Fatalf("commit message missing:\n%s", out)
	}
	if !strings.Contains(out, "a.txt") {
		t.Fatalf("changed file missing:\n%s", out)
	}
}
