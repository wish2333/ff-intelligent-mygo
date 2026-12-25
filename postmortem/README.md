# Postmortems（事故复盘库）

本目录记录 `ff-intelligent-mygo` 在开发、迁移、UI 并发与桌面打包过程中踩过的真实故障根因与防线。

**强制规则**：修改相关模块前，先阅读对应复盘，禁止重复引入已被修复的反模式。

| 编号 | 事故主题 | 涉及模块 | 核心防线 |
| --- | --- | --- | --- |
| [001](001-signal-off-main-thread-crash.md) | 导入文件后后台协程直接写 `ui.Signal` 导致闪退 | `internal/uiapp/` | 所有后台 goroutine 回写 Signal 必须经由 `AppState.PostUI` 切回 UI 主线程 |
| [002](002-macos-psn-launch-arg.md) | macOS `.app` 双击启动时 `-psn_*` 参数被 CLI 误判退出 | `internal/cli/cli.go` | `ShouldLaunchGUI` 过滤 LaunchServices 注入的 `-psn_` 参数 |
| [003](003-macos-iconutil-sandbox-fallback.md) | macOS 打包脚本在无 PIL / 沙盒临时目录下 `iconutil` 失败 | `scripts/build-macos-app.sh` | 纯 Go 标准库生成 PNG + `sips` + 纯 Go ICNS 容器回退 |
| [004](004-builtin-preset-id-contract.md) | 内置预设 ID 变更引发 CLI、文档与测试契约断裂 | `internal/preset/`, `internal/cli/` | 保留全部 8 个 `builtin-*` 稳定 ID，只允许优化参数与说明或新增 ID |
| [005](005-video-effect-seek-loop.md) | 视频预览在 `ui.Effect` 中读取 `player.Position()` 导致 1 秒循环跳回 | `internal/uiapp/video_preview.go` | 双向播放头/滑块同步必须使用 `ui.Watch`（非追踪回调），禁止在 `ui.Effect` 中交叉读写 |
| [006](006-dynamic-button-teardown-on-tick.md) | 高频 Signal 包裹播放器按钮导致播放中 50–70% 点击失灵 | `internal/uiapp/video_preview.go` | 交互按钮禁止放在高频 `ui.Dynamic` 中，改用 `ui.Button(func() string)` 与局部 `ui.Text(func() string)` |
