# FF Intelligent Agent CLI 规范

本 CLI 专为 AI Agent（Claude Code、Gemini CLI、Codex 等）及自动化脚本设计，与原生桌面 UI 共享同一套 `internal/` 核心引擎。

## 设计原则

1. **自发现（Self-Discovery）**：Agent 无需阅读源码，只需执行 `ff-intelligent guide --json` 和 `ff-intelligent schema` 即可获得完整命令、参数约束与推荐流程。
2. **结构化输出（Structured Output）**：所有业务子命令均支持 `--json`，固定返回：
   ```json
   {
     "ok": true,
     "command": "build",
     "data": {},
     "error": "",
     "hints": []
   }
   ```
3. **确定性退出码（Deterministic Exit Codes）**：
   - `0`：成功
   - `1`：运行时或 FFmpeg 执行失败
   - `2`：参数错误或业务规则校验失败
   - `3`：缺少外部依赖（`ffmpeg` / `ffprobe` / `auto-editor` 未找到）
4. **安全预检（Dry-Run First）**：`build` 或 `run --dry-run` 会在执行前校验所有互斥规则并返回精确 `argv` 与 `output_path`。

## 推荐 Agent 调用链路

1. `ff-intelligent doctor --json` — 检查 FFmpeg、ffprobe 与硬件编码器（如 `h264_videotoolbox`、`h264_nvenc`）。
2. `ff-intelligent probe <file> --json` — 读取源文件分辨率、编码与时长。
3. `ff-intelligent preset list --json` — 查看可用内置与自定义预设。
4. `ff-intelligent build -i <file> ... --json` — 生成并校验命令。
5. `ff-intelligent run -i <file> ... --json` — 执行并读取输出文件大小、耗时与日志尾部。
