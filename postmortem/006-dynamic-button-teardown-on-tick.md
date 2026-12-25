# Postmortem 006: 高频 Signal 包裹交互按钮导致播放中点击 50–70% 概率失灵

- **日期**：2026-12-25
- **影响范围**：`internal/uiapp/video_preview.go`（浮窗播放器控制栏与裁剪页播放器控制栏）
- **严重程度**：P1（视频播放期间暂停、快进退、静音、倍速、出入点按钮高频失灵）

## 现象

视频处于播放状态时，点击播放器的暂停、快进/快退、静音、倍速等按钮有 50%–70% 的概率毫无反应；暂停状态下点击则完全正常。

## 根因分析

播放控制栏将**整行按钮**与**播放时间文字**放在了同一个 `ui.Dynamic` 闭包内，且在该闭包顶部调用了 `player.Position().Seconds()`：

1. `player.Position()` 在播放期间约每 **250ms** 触发一次响应式更新。
2. 每次 `Position()` tick 都会让整个 `ui.Dynamic` **销毁并重建**内部所有按钮节点（`ui.PrimaryButton`、`ui.Button`）。
3. 人类一次正常鼠标点击（`MouseDown` 到 `MouseUp` 约耗时 100–180ms）有超过一半的概率刚好跨过 250ms 的重建边界；一旦被按下的按钮节点在 `MouseUp` 之前被销毁替换，`OnClick` 回调就会彻底丢失。

## 修复方案

遵循 MyGo 官方 `examples/video/main.go` 的细粒度绑定模式：

1. **移除控制栏外层的 `ui.Dynamic`**，整行 `ui.Row` 及其所有按钮只创建一次。
2. 需要动态切换文字的按钮直接传入**响应式文本闭包** `func() string`（`ui.PrimaryButton(func() string { ... })` / `ui.Button(func() string { ... })`），仅在状态变化时原地更新文字，不销毁按钮实例。
3. 将 `player.Position()` 的订阅严格收敛到时间显示节点 `ui.Text(func() string { ... })` 内部；点击事件（如 `-5s`、`入点`、`出点`）仅在 `OnClick` 回调中即时读取当前时间。

## 工程护栏

- **严禁**把交互控件（按钮、输入框、滑块）放在订阅了高频 tick 信号（如视频 `Position()`、音频电平、高频进度条）的 `ui.Dynamic` 内。
- 凡是只需要更新按钮文字或单个标签的场景，优先使用 `ui.Button(func() string)` / `ui.Text(func() string)`，将响应式更新粒度控制在文本节点而非子树重建。
