# Postmortem 002：macOS `.app` 双击启动时 `-psn_*` 参数被 CLI 误判

## 现象
通过 Finder 双击打包好的 `FF Intelligent.app` 时，应用图标在 Dock 弹跳一下后立即退出，无法打开桌面窗口；但在终端直接运行 `bin/ff-intelligent` 却正常启动。

## 根因
1. 本项目采用单二进制双模式入口：无参数或传入 `gui` 启动原生桌面 UI，传入其他参数则走无头 CLI。
2. macOS 的 LaunchServices 在部分启动路径下会自动向二进制注入 Process Serial Number 参数（形如 `-psn_0_1234567`）。
3. 早期入口逻辑只判断 `len(args) == 0 || args[0] == "gui"`，遇到 `-psn_*` 时将其误判为未知 CLI 子命令，直接返回 exit code 2 并退出。

## 修复方案
- 在 `internal/cli/cli.go` 中提取 `ShouldLaunchGUI(args []string) bool`，对 `args` 进行过滤，忽略所有以 `-psn_` 开头的系统注入参数后再判定是否进入 GUI 模式。

## 长期防线
- 任何单二进制双模式（GUI + CLI）桌面工具，在入口分发前必须过滤平台启动器注入的系统参数（如 macOS 的 `-psn_*`）。
- 保留 `cli_test.go` 中对 `ShouldLaunchGUI([]string{"-psn_0_98765"})` 的回归单元测试。
