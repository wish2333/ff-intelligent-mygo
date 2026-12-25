# FF Intelligent (MyGo Native UI + Agent CLI)

使用 **Go + MyGo 原生 UI** 重写的 `ff-intelligent`：单二进制、无 WebView、无 cgo、可跨平台交叉编译，同时内建面向 AI Agent 的无头 CLI。

## 快速开始

```bash
# 运行全部单元测试（含无窗口原生 UI 测试与 CLI 契约测试）
go test ./...

# 编译单二进制
go build -o bin/ff-intelligent ./cmd/ff-intelligent

# 启动原生桌面 UI
./bin/ff-intelligent
# 或
./bin/ff-intelligent gui
```

## 面向 Agent 的 CLI 入口

所有子命令均在无头模式下运行，不会拉起 GUI 窗口，并支持 `--json` 输出统一信封 `{ok, command, data, error, hints}`。

```bash
# 1. Agent 自发现手册（命令、退出码、推荐工作流）
./bin/ff-intelligent guide --json

# 2. 获取 TaskConfig 的 JSON Schema
./bin/ff-intelligent schema

# 3. 环境与硬件编码器体检
./bin/ff-intelligent doctor --json

# 4. 探测媒体元数据
./bin/ff-intelligent probe input.mov --json

# 5. 仅校验并生成精确 FFmpeg 命令（不执行）
./bin/ff-intelligent build -i input.mov --preset builtin-h264-balanced --json

# 6. 执行转码（支持 --dry-run）
./bin/ff-intelligent run -i input.mov -o output.mp4 --preset builtin-h264-balanced --json
```

更多文档见：
- `docs/record/v0.1.0.md`（v0.1.0 版本发布记录）
- `docs/migration-guide.md`（从 `ff-intelligent-neo` 迁移说明）
- `docs/cli-agent-guide.md`（Agent 无头 CLI 使用指南）
- `docs/migration-roadmap.md`（阶段 0–3 迁移路线图）
