package journal

import (
	"fmt"
	"os"
	"path/filepath"
)

// Required sections of an entry.
var Required = []string{"Did", "Learned", "Next"}

// MinimumWords is the word count below which an entry counts as thin.
const MinimumWords = 20

// MaxPhotoBytes is the size above which a referenced photo is flagged.
const MaxPhotoBytes = 2 << 20

// Problem is one thing the checks found.
type Problem struct {
	Date    string
	Message string
}

func (p Problem) String() string {
	if p.Date == "" {
		return p.Message
	}
	return fmt.Sprintf("%s: %s", p.Date, p.Message)
}

func (j *Journal) problems() []Problem {
	var out []Problem

	for _, e := range j.Entries {
		present := map[string]bool{}
		for _, s := range e.Sections {
			present[s.Name] = true
		}
		for _, want := range Required {
			if !present[want] {
				out = append(out, Problem{e.Date, fmt.Sprintf(`missing section "### %s"`, want)})
			}
		}
		if e.Words < MinimumWords {
			out = append(out, Problem{e.Date, fmt.Sprintf("entry is short (%d words, want %d)", e.Words, MinimumWords)})
		}
		for _, ref := range e.Photos {
			p := ref
			if !filepath.IsAbs(p) {
				p = filepath.Join(j.Root, filepath.FromSlash(ref))
			}
			info, err := os.Stat(p)
			if err != nil {
				out = append(out, Problem{e.Date, fmt.Sprintf("photo missing: %s", ref)})
				continue
			}
			if info.Size() > MaxPhotoBytes {
				out = append(out, Problem{e.Date, fmt.Sprintf("photo over 2 MB: %s (%.1f MB)", ref, float64(info.Size())/(1<<20))})
			}
		}
	}

	if len(j.Entries) == 0 {
		out = append(out, Problem{"", "no entries yet"})
	}
	return out
}

// TodayProblem reports whether today has no entry, which the git commit guard
// uses.
func (j *Journal) TodayProblem(today string) string {
	if j.Entry(today) == nil {
		return "no entry for " + today
	}
	return ""
}

// PhotoPaths returns the set of paths referenced by entries, relative to root,
// so the files view can mark files that appear in the journal.
func (j *Journal) PhotoPaths() map[string]bool {
	out := map[string]bool{}
	for _, e := range j.Entries {
		for _, ref := range e.Photos {
			out[filepath.Clean(filepath.FromSlash(ref))] = true
		}
	}
	return out
}
