# Postmortem 004：内置预设 ID 属于跨端公开契约

## 现象
调整内置预设列表时，如果随意重命名内置预设的 `ID` 字段（例如将 `builtin-h264-balanced` 改为新名称），会导致：
- 无头 CLI 示例命令（`ff-intelligent transcode --preset builtin-h264-balanced`）失效；
- `ff-intelligent guide --json` 输出的推荐预设与实际预设列表脱节；
- `AppState` 默认选中预设、用户历史配置与 `cli_test.go` 断言全部失败。

## 根因
内置预设 ID 不仅是 UI 下拉菜单的展示键，更是 **UI、CLI、AI Agent 自发现指南（`guide.go`）与 README 文档之间的稳定契约**。

## 修复方案与长期防线
- 冻结以下 8 个核心内置预设 ID，**禁止重命名或删除**（仅允许优化其编码参数与说明文案，或在其之外追加新 ID）：
  - `builtin-h264-balanced`
  - `builtin-hevc-compact`
  - `builtin-av1-compact`
  - `builtin-remux-mp4`
  - `builtin-social-720p`
  - `builtin-audio-m4a`
  - `builtin-audio-mp3`
  - `builtin-gif-compact`
- 修改 `internal/preset/preset.go` 时，必须同步检查 `internal/cli/guide.go`、`internal/uiapp/state.go` 与 `internal/cli/cli_test.go`。
