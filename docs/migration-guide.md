# 迁移说明文档（ff-intelligent-neo v2.2.6 → ff-intelligent-mygo v0.1.0）

本文档说明从旧版 **ff-intelligent-neo**（Python + Vue 3 + PyWebView）迁移到新版 **ff-intelligent-mygo**（Go + MyGo 原生 UI + Agent CLI）的架构变化、模块对照、数据兼容性、CLI 接入与构建指南。

## 1. 架构对比

| 维度 | ff-intelligent-neo (v2.2.6) | ff-intelligent-mygo (v0.1.0) |
|------|-----------------------------|------------------------------|
| 运行时与 UI | Python 3 + PyWebView + Vue 3 / TypeScript | 单一 Go 二进制 + MyGo GPU 原生 UI |
| 外部运行依赖 | Python 环境、系统 WebView2 / WKWebView | 仅需外部 `ffmpeg` / `ffprobe`（可选 `auto-editor`） |
| 代码规模 | ~16,800 行（Python + Vue/TS + 桥接层） | 6,268 行纯 Go（30 个文件） |
| cgo 与交叉编译 | 需按平台打包 Python 运行时与前端资源 | 零 cgo，原生支持 macOS `arm64` 与 Windows `amd64` 交叉编译 |
| 产物大小 | 打包后数十至上百 MB | macOS 16 MB / Windows 18 MB 单文件 |
| AI Agent 自动化 | 无独立无头 CLI，依赖 GUI 交互 | 内建无头 Agent CLI（`guide --json` / `schema` / `--dry-run`） |

## 2. 模块与页面对照表

### 后端核心模块对照

| 旧版 (`ff-intelligent-neo`) | 新版 (`ff-intelligent-mygo`) | 迁移说明 |
|-----------------------------|------------------------------|----------|
| `core/models.py` + `docs/StateMachine.md` | `internal/model/model.go` | 完整保留 6 态状态机、转换约束、`Reset`/`Retry` 语义与 JSON 字段名 |
| `core/process_control.py` | `internal/proc/proc_{unix,windows}.go` | Unix `SIGSTOP/SIGCONT`；Windows 改为标准库 `syscall.NewLazyDLL("ntdll.dll")` 零 cgo 实现 |
| `core/ffmpeg_setup.py` + `core/media_probe.py` | `internal/ffmpeg/{detect,probe}.go` | 探测 `ffmpeg`/`ffprobe`/`auto-editor` 与硬件编码器（VideoToolbox / NVENC / AMF / QSV） |
| `core/command_builder.py` | `internal/ffmpeg/builder.go` | 100% 迁移校验规则、优先级滤镜链、水印、6 模式横竖屏、混流/字幕、3 种合并模式、自定义参数拆分与路径防穿越 |
| `core/auto_editor_runner.py` | `internal/autoeditor/autoeditor.go` | 100% 迁移输入校验、31 项 CLI 参数、`--progress machine` 解析与 `NO_COLOR=1` 执行 |
| `core/task_queue.py` + `core/task_runner.py` | `internal/queue/queue.go` + `internal/runner/{runner,manager}.go` | Worker Pool 并发调度，原生统一支持 `ffmpeg` 与 `auto_editor` 两类任务 |
| `core/config_manager.py` + `core/preset_manager.py` | `internal/config/config.go` + `internal/preset/preset.go` | JSON 持久化与内置/自定义预设管理 |
| `main.py`（47 个 `@expose` 桥接方法） | `internal/uiapp/state.go` + `internal/cli/cli.go` | 移除 WebView IPC 桥接，UI 与 CLI 直接调用同一套 Go 引擎 |

### 前端页面对照（全部 7 页）

| 旧版 Vue 页面 (`frontend/src/pages/`) | 新版 MyGo 原生页 (`internal/uiapp/`) |
|---------------------------------------|--------------------------------------|
| `TaskQueuePage.vue` | `page_queue.go`（含原生 `OnFileDrop`、实时进度条与内联日志） |
| `CommandConfigPage.vue` | `page_config.go`（转码 / 滤镜与画幅 / 视频裁剪 + 实时预览校验） |
| `AudioSubtitlePage.vue` | `page_avsmix.go`（外部音轨 + 软/硬字幕） |
| `MergePage.vue` | `page_merge.go`（拖入 + 上移/下移重排 + 片头片尾 + 3 模式） |
| `CustomCommandPage.vue` | `page_custom.go`（输入/输出侧参数智能拆分） |
| `AutoCutPage.vue` | `page_autocut.go`（Auto-Editor 参数与队列执行） |
| `SettingsPage.vue` | `page_settings.go`（路径配置、并发数、主题/语言、防休眠/通知开关） |

## 3. 配置与数据兼容性

- **字段级 JSON 兼容**：`TaskConfig`、`TranscodeConfig`、`FilterConfig`、`ClipConfig`、`MergeConfig`、`AudioSubtitleConfig`、`CustomCommandConfig` 及 `AppSettings` 均沿用与旧版一致的 `snake_case` JSON 字段名。
- **队列恢复机制**：启动加载 `queue.json` 时，若存在上次异常中断遗留的 `running` / `paused` 任务，会自动安全回退为 `pending` 状态，避免僵尸任务。
- **外部工具路径**：`settings.json` 中 `ffmpeg_path` / `ffprobe_path` / `auto_editor_path` 留空时自动从系统 `PATH` 检测；也可在设置页手动指定路径并点击「重新检测」。

## 4. 新增能力：面向 AI Agent 的无头 CLI

旧版仅支持桌面界面交互，新版在同一个二进制中内建了完整的无头 CLI，供脚本与 AI Agent 直接编排：

```bash
# 1. 获取机器可读的命令指南与推荐调用流
./bin/ff-intelligent guide --json

# 2. 获取 TaskConfig 的 JSON Schema
./bin/ff-intelligent schema

# 3. 环境与硬件编码器体检
./bin/ff-intelligent doctor --json

# 4. 校验并预览命令（支持 --dry-run，不实际执行）
./bin/ff-intelligent build -i input.mp4 --aspect H2V-T --watermark logo.png --json
./bin/ff-intelligent merge -i a.mp4 -i b.mp4 --mode filter_complex --dry-run --json
./bin/ff-intelligent avsmix -i video.mp4 --subtitle sub.srt --subtitle-mode burn --dry-run --json
./bin/ff-intelligent auto-cut -i talk.mp4 --threshold 0.04 --margin 0.2s --dry-run --json
```

完整参数与退出码约定见 [`docs/cli-agent-guide.md`](cli-agent-guide.md)。

## 5. 开发、测试与跨平台构建指南

### 本地测试与构建（macOS / Windows）

```bash
# 运行全部单元测试（含无头 MyGo UI 7 页导航与线程安全测试）
go test -v -count=1 ./...

# 构建当前平台原生二进制
go build -o bin/ff-intelligent ./cmd/ff-intelligent

# 在 macOS 上零 cgo 交叉编译 Windows 64 位二进制
GOOS=windows GOARCH=amd64 go build -o bin/ff-intelligent.exe ./cmd/ff-intelligent
```

### 离线 / 沙箱环境构建说明

如果处于无外网或受限 TLS 环境且本地已有 Go 模块缓存（包含 `github.com/egoist/mygo@v1.0.0-beta.16`），可显式指定离线缓存构建：

```bash
export GOMODCACHE="$HOME/go/pkg/mod"
export GOPROXY=off
export GOSUMDB=off
go test ./...
```

### 线程安全开发约定（MyGo）

- `ui.Signal` 只能在 UI 主线程读写。所有异步操作（`mygo.Dialog.Open`、`ffprobe` 探测、`runner.Manager` 进度/状态回调）都必须经 `AppState.PostUI(fn)`（底层调用 `ui.Context.Post`）回到 UI 主线程后再修改 Signal。
- `mygo.Theme.SetSource`、`mygo.Power.KeepAwake` 与 `mygo.NewNotification` 依赖原生主事件循环，需在 `nativeRuntime == true` 时调用，确保无头 `ui.NewTester` 测试不阻塞。
