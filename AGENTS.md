# AGENTS.md — ff-intelligent-mygo

This repository is the Go + MyGo Native UI rewrite of `ff-intelligent-neo`, designed as a **single dual-mode binary**:
- **Native Desktop UI** (`ff-intelligent` or `ff-intelligent gui`): Pure-Go GPU-rendered UI via `github.com/egoist/mygo` (no WebView, no cgo).
- **Agent-Ready Headless CLI** (`ff-intelligent <subcommand> ...`): Zero-GUI, structured JSON output, self-describing schema & guide, deterministic exit codes.

## Architectural Rules

1. **Single Source of Truth**: Both Native UI (`internal/uiapp`) and CLI (`internal/cli`) MUST call the same packages under `internal/` (`model`, `ffmpeg`, `proc`, `queue`, `runner`, `preset`, `config`). Never duplicate command generation or validation rules in UI code.
2. **Headless CLI Isolation**: Running any CLI subcommand must NEVER initialize `mygo.App` or GPU/window subsystems.
3. **Agent CLI Contract**:
   - Every operational command supports `--json` returning `{ok, command, data, error, hints}`.
   - Exit codes are fixed: `0` (ok), `1` (runtime/FFmpeg error), `2` (invalid arg / validation error), `3` (missing external binary).
   - `ff-intelligent guide --json` and `ff-intelligent schema` are the canonical self-discovery entry points for AI Agents.
4. **Cross-Platform Process Control**: Keep `internal/proc` cgo-free (`Setpgid` + `SIGSTOP`/`SIGCONT` on Unix; `syscall.NewLazyDLL("ntdll.dll")` on Windows).
5. **UI Main-Thread & Fine-Grained Reactivity**: Never mutate `ui.Signal` off the UI main thread (always marshal through `AppState.PostUI`), and isolate high-frequency task progress ticks to per-task signals (`AppState.TaskProgressSignal`) instead of bumping global `Revision`.

## Postmortems (Read Before Modifying)

Before changing UI concurrency, CLI entry dispatch, macOS packaging scripts, or built-in presets, read the relevant incident report in [`postmortem/README.md`](postmortem/README.md) to avoid repeating resolved regressions:
- `postmortem/001-signal-off-main-thread-crash.md` — `ui.Signal` off-main-thread crash (`PostUI` contract)
- `postmortem/002-macos-psn-launch-arg.md` — macOS LaunchServices `-psn_*` argument filtering
- `postmortem/003-macos-iconutil-sandbox-fallback.md` — Pure-Go PNG + ICNS fallback without Python/PIL
- `postmortem/004-builtin-preset-id-contract.md` — Frozen `builtin-*` preset ID contract across UI/CLI/Docs

## Build & Test

```bash
go test ./...
go build -o bin/ff-intelligent ./cmd/ff-intelligent

# Cross-compile Windows amd64 from macOS (zero cgo)
GOOS=windows GOARCH=amd64 go build -o bin/ff-intelligent.exe ./cmd/ff-intelligent
```
