# Postmortem 001：导入文件后跨协程修改 `ui.Signal` 导致闪退

## 现象
用户在任务队列页点击「添加文件」或拖放导入音视频文件后，应用在 `ffprobe` 探测完成或文件选择器返回瞬间直接闪退。

## 根因
1. MyGo 的原生文件对话框（`mygo.Dialog.Open`）在后台 goroutine 执行以避免阻塞主事件循环；同时 `AddFiles` 会启动后台 goroutine 异步调用 `ffprobe` 获取视频时长。
2. 早期实现直接在后台 goroutine 中调用 `s.Revision.Update(...)`、`s.ToastMsg.Set(...)` 等 `ui.Signal` 写操作。
3. MyGo 的响应式引擎与 GPU 渲染管线严格要求 Signal 读写必须在 UI 主线程执行；跨协程修改触发了竞争/主线程断言崩溃。

## 修复方案
- 在 `NewAppState()` 中捕获主线程上下文 `uiCtx: ui.Current()`。
- 封装 `AppState.PostUI(fn func())`，统一通过 `s.uiCtx.Post(fn)` 将状态更新投递回 UI 主线程。
- 所有异步回调（`PickFiles`、`PickDirectory`、`AddFiles` 的 `ffprobe`、`RunPreviewClip`、`InspectFile`、`runner.Manager` 的 `onChange`/`onProgress`/`onLog`/`onActiveChange`）全部强制包裹在 `st.PostUI(...)` 中。

## 长期防线
- **禁止**在任何 `go func()` 内部直接调用 `.Set()`、`.Update()`、`st.Notify()`、`st.Bump()` 或 `st.UpdateTaskProgress()`。
- 在 `internal/uiapp/app_test.go` 中保留并发投递测试（`TestImportFilesCompletedMetricsAndFilters`），模拟后台 goroutine 通过 `PostUI` 写队列与进度信号。
