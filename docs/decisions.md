# Decisions

Numbered, newest last. One short entry per decision that constrains future work.

## 0001 — Hackatime via a project-local config, activated by an env var

`~/.wakatime.cfg` carries `sync_ai_disabled = true` for the user globally and must not be edited.
wakatime-cli only honours a repo-local `.wakatime.cfg` when `WAKATIME_HOME` points at the repo, verified
with `--config-read`. Therefore: config in the repo (gitignored, key inside, mode 600) plus one fish
`conf.d` hook that exports `WAKATIME_HOME` for repos carrying such a config.

Rejected: a project `.wakatime` file (documented by Hackatime) — on wakatime-cli v2.28.4 its presence
sends heartbeats to `api.wakatime.com` regardless of `api_url`, so it would break tracking silently.

## 0002 — `exclude_unknown_project = true`

Hackatime stores heartbeats without a detected project under a `<<LAST_PROJECT>>` bucket. Dropping them
keeps per-project hours honest instead of borrowing time from unrelated activity.

## 0003 — Work happens in `/home/milind/Codes/tty/logsmith`

The user's own clone on `main`. Capy cannot move a thread onto a personal device on its own, so file work
is done through shell writes there. Consequence: `pr_create` needs a pushed branch rather than a worktree.

## 0004 — Documentation files instead of relying on chat history

`AGENTS.md` (read automatically each session), `docs/spec.md` (what to build), `docs/decisions.md` (why).
Kept short so they stay accurate.

## 0005 — Go + Bubbletea/Lipgloss

One static binary, no runtime to install for anyone who clones the repo, and the module proxy was
verified reachable on this machine. Photo shrinking will add `golang.org/x/image` when the photo
pipeline lands.

## 0006 — Build in slices, three views first

Slice 1 is the three views with real journal/git/files behaviour behind them. Photo attach, hardware
inspectors (`internal/hw`), the Timeline tab and the `new`/`check`/`export` commands follow as
separate slices so each one ships working.
