# AGENTS.md — ff-intelligent-mygo 工程协作规范

本仓库是 `ff-intelligent-neo` 的 **Go + MyGo 原生桌面 UI** 重写版本，采用**单二进制双模式**架构：
- **原生桌面 UI**（`ff-intelligent` 或 `ff-intelligent gui`）：基于 `github.com/egoist/mygo` 的纯 Go GPU 原生界面（无 WebView、零 CGO）。
- **面向 AI Agent 的无头 CLI**（`ff-intelligent <子命令> ...`）：不拉起 GUI、结构化 JSON 输出、自描述 Schema 与引导手册、确定性退出码。

## 核心架构规范

1. **单一事实来源（Single Source of Truth）**：原生 UI（`internal/uiapp`）与 CLI（`internal/cli`）必须共同调用 `internal/` 下的核心包（`model`、`ffmpeg`、`proc`、`queue`、`runner`、`preset`、`config`），禁止在 UI 层重复编写命令拼装或参数校验逻辑。
2. **无头 CLI 彻底隔离**：执行任何 CLI 子命令时，绝不能初始化 `mygo.App` 或任何 GPU / 窗口子系统。
3. **Agent CLI 契约**：
   - 所有业务子命令均支持 `--json`，统一返回 `{ok, command, data, error, hints}`。
   - 退出码固定：`0`（成功）、`1`（运行时 / FFmpeg 错误）、`2`（参数错误 / 校验失败）、`3`（缺少外部依赖）。
   - `ff-intelligent guide --json` 与 `ff-intelligent schema` 是 AI Agent 的标准自发现入口。
4. **跨平台零 CGO 进程控制**：`internal/proc` 保持零 CGO 实现（Unix 使用 `Setpgid` + `SIGSTOP`/`SIGCONT`；Windows 使用 `syscall.NewLazyDLL("ntdll.dll")`）。
5. **UI 主线程安全与细粒度响应式隔离**：
   - 严禁在后台协程直接写 `ui.Signal`，必须经由 `AppState.PostUI` 切回 UI 主线程。
   - 高频任务进度刷新必须隔离到单任务信号（`AppState.TaskProgressSignal`），禁止触发全局 `Revision` 重建。
   - 双向同步（如播放头与进度条）必须使用 `ui.Watch`，交互按钮禁止包裹在高频 `ui.Dynamic` 内。

## 事故复盘库（修改相关模块前必读）

在修改 UI 并发、视频播放、CLI 启动分发、macOS 打包脚本或内置预设前，必须先查阅 [`postmortem/README.md`](postmortem/README.md)，避免重复引入已解决的回归故障：
- `postmortem/001-signal-off-main-thread-crash.md` — 后台协程写 `ui.Signal` 闪退（`PostUI` 约束）
- `postmortem/002-macos-psn-launch-arg.md` — macOS LaunchServices `-psn_*` 启动参数过滤
- `postmortem/003-macos-iconutil-sandbox-fallback.md` — 无 Python/PIL 时的纯 Go PNG + ICNS 打包回退
- `postmortem/004-builtin-preset-id-contract.md` — 跨 UI / CLI / 文档的 `builtin-*` 预设 ID 契约冻结
- `postmortem/005-video-effect-seek-loop.md` — `ui.Effect` 订阅 `Position()` 导致的视频 1 秒循环跳回
- `postmortem/006-dynamic-button-teardown-on-tick.md` — 高频 `ui.Dynamic` 包裹播放按钮导致点击偶发失灵

## 构建与测试

```bash
# 运行全部单元测试
go test -v -count=1 ./...

# 构建当前平台二进制（零 CGO）
CGO_ENABLED=0 go build -o bin/ff-intelligent ./cmd/ff-intelligent

# 在 macOS 上交叉编译 Windows 64 位二进制（零 CGO）
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o bin/ff-intelligent.exe ./cmd/ff-intelligent

# 构建 macOS .app 应用包
./scripts/build-macos-app.sh
```
