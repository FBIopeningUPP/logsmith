# logsmith — spec

logsmith is a terminal app for keeping a build journal inside your git repo. It works for any
project, with extra tools for hardware.

## The one idea

Your journal is a plain file, `JOURNAL.md`, in your repo. logsmith helps you write it, checks it,
and ties it to your files, git and hours. No accounts, no cloud. Anyone can read the file without
the tool.

## What you see

```
logsmith  my-drone  main  3 changed  ● tracking 1h 20m / 10h  entry: ok
[1 Journal] [2 Files] [3 Git] [4 Timeline]
```

### 1. Journal

- list of entries with date, word count, photo count, check icon
- preview of the selected entry
- `n` new entry for today (from a blank template), `e` edit in `$EDITOR`, `d` delete, `c` run checks
- `p` attach a photo (copies and shrinks it) — later phase

### 2. Files

- project tree with markers: changed, staged, used in a journal entry
- preview: text, markdown, images
- info panel for hardware files: STL triangle count and size, KiCad footprint count, G-code print
  time and filament — later phase

### 3. Git

- status, stage, unstage, commit, push
- commit message prefilled `journal: YYYY-MM-DD`
- guard: committing with no entry today asks "commit anyway" or "write entry first"

### 4. Timeline — later phase

- hours per day from Hackatime, days with hours but no entry

## Commands

- `logsmith` — open the app
- `logsmith new` — new project folder (git, journal, config) — later phase
- `logsmith check` — print problems, `--strict` fails in CI — later phase
- `logsmith export` — print a submission summary — later phase

## Checks

- missing section, short entry, missing photo, broken photo link
- image over 2 MB
- days with commits but no entry — later phase

## Rules

- logsmith never writes entries for you and never backdates. It only gives a blank template.
- Network is used only for git push, Hackatime and GitHub, and only when turned on.

## Status

Slice 1 (this build): three views, journal parse/render/new/edit/delete, checks for sections,
word count, photo links and size, files tree with changed/staged/journal markers and text preview,
git status/stage/unstage/commit/push with the no-entry guard.
