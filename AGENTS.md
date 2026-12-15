# logsmith

Terminal app. Shipped as a Hack Club project; coded time is tracked with Hackatime.

Status: slice 1 built — three views (Journal, Files, Git), journal parse/new/edit/delete, checks,
files tree, git stage/commit/push with the no-entry guard. Full spec in `docs/spec.md`.

## Layout

```
cmd/logsmith        entry point, subcommand dispatch
internal/journal    JOURNAL.md parse, entries, checks
internal/gitx       git binary wrapper: status, stage, commit, push, log
internal/files      tree walk with changed/staged/journal markers, previews
internal/tui        bubbletea model: header, tabs, three views
```

Run `go run ./cmd/logsmith` inside a repo. `go test ./...`, `go vet ./...`.
`LOGSMITH_PREVIEW=1 LOGSMITH_PREVIEW_ROOT=<dir> go test ./internal/tui -run PreviewFrames -v`
prints the three rendered views without needing a real terminal.

## Open questions (answer these before building)

- One-line pitch: what does logsmith do?
- Stack: Go + Bubbletea (current proposal) / Rust + Ratatui / Node + Ink.
- First command to implement.

## Rules for agents working here

- Do not commit or modify `.wakatime.cfg`; it holds the Hackatime API key and is gitignored.
- Never add a `.wakatime` (no extension) file in this repo. wakatime-cli v2.28.4 detects it and
  reroutes heartbeats to `https://api.wakatime.com/api/v1`, silently breaking Hackatime tracking.
- Do not fabricate tracking data: no backfilled, re-timestamped, or hand-written heartbeats.
- Keep the committed tree minimal; local state and secrets stay out of git.
- The user works in this folder (`/home/milind/Codes/tty/logsmith`), not in a Capy worktree.

## Tracking setup (already done)

- `.wakatime.cfg` (gitignored, mode 600): Hackatime `api_url`, key, `sync_ai_disabled = false`,
  `exclude_unknown_project = true`, excludes for `node_modules`, `target`, `dist`, `build`, lockfiles.
- `~/.config/fish/conf.d/logsmith-hackatime.fish` exports `WAKATIME_HOME` when cwd is inside a git repo
  containing a Hackatime `.wakatime.cfg`; unsets it on leaving. `~/.wakatime.cfg` is never modified.
- A repo-local `.wakatime.cfg` is ignored by wakatime-cli unless `WAKATIME_HOME` points at it.
- Project name comes from git (`logsmith`). Hackatime counts a gap between heartbeats up to 120 s,
  so idle time does not accrue.
- Editor heartbeats only use this cfg when the editor is launched from a shell in this repo.

## Tracking during agent work

The user enabled agent heartbeats alongside their own editor tracking. After editing files here, emit one
real heartbeat per touched file (never invented timestamps, never backfill):

```
~/.capy/work/hb-logsmith.sh <path-relative-to-repo>
```

That helper runs wakatime-cli with the project cfg, `--category "ai coding"` and `--sync-ai-disabled` so it
records the edit without importing machine-wide AI transcripts. Hackatime only credits gaps of 120 s or
less between heartbeats, so a lone heartbeat after a pause adds zero minutes.

## Decisions

See `docs/decisions.md`. Spec lives in `docs/spec.md`.
