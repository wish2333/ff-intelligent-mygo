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

## Build & Test

```bash
go test ./...
go build -o bin/ff-intelligent ./cmd/ff-intelligent

# Cross-compile Windows amd64 from macOS (zero cgo)
GOOS=windows GOARCH=amd64 go build -o bin/ff-intelligent.exe ./cmd/ff-intelligent
```
