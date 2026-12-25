# Postmortem 005: 视频预览在 `ui.Effect` 中读取 `player.Position()` 导致 1 秒循环跳回

## 现象

在「命令配置 → 视频裁剪」中载入本地视频并点击播放后，画面与音频每前进约 0.5–1 秒就会自动跳回起点，表现为始终在时间轴开头 1 秒内循环播放。

## 根因

此前拖动条回写播放器的逻辑使用了 `ui.Effect`：

```go
ui.Effect(func() {
    target := st.PreviewScrubSec.Get()
    if math.Abs(player.Position().Seconds()-target) > 0.35 {
        player.Seek(time.Duration(target * float64(time.Second)))
    }
})
```

在 MyGo 的 `ui.VideoPlayer` 实现中，`player.Position()` 内部会调用 `p.pos.Get()`，而引擎每 250ms 会推进一次 `p.pos` 信号。因此：

1. 该 `ui.Effect` 不仅订阅了 `PreviewScrubSec`，还**意外订阅了 `player.pos`**。
2. 播放正常推进到 `0.5s` 时，`p.pos` 变化触发 `Effect` 重跑，此时 `PreviewScrubSec` 仍为 `0.0s`，满足 `|0.5 - 0.0| > 0.35`，于是代码错误地调用 `player.Seek(0)` 把播放头拉回起点。
3. 另外，若在 `Effect` 中通过布尔锁 `syncing = true; sig.Set(...); syncing = false` 来防回环，也会因为 MyGo 的 `Signal.Set` 在 flush 阶段会将下游 `Effect` 入队延后执行而失效（下游 `Effect` 执行时 `syncing` 已被重置为 `false`）。

## 防线与规范

涉及**双向状态同步**（播放器播放头 ↔ 拖动条、可视化区间条 ↔ 文本输入框）时，**禁止使用 `ui.Effect`**，必须遵循 MyGo 官方 `examples/video` 的 `ui.Watch` 模式：

```go
// 仅追踪 sourceFn（第一参），applyFn（第二参）在非追踪上下文中执行，不会产生反向订阅
ui.Watch(func() float64 { return player.Position().Seconds() }, func(v, _ float64) {
    st.PreviewScrubSec.Set(v)
})
ui.Watch(st.PreviewScrubSec.Get, func(v, _ float64) {
    if math.Abs(v-player.Position().Seconds()) > 0.3 {
        player.Seek(time.Duration(v * float64(time.Second)))
    }
})
```

- `ui.Watch` 仅依赖 `sourceFn` 中读取的 Signal，回调内读取 `player.Position()` 或写入其他 Signal 均不建立依赖、不触发 `WriteInOwnedScope` 警告。
- 播放自然推进时，`PreviewScrubSec` 被更新为与 `player.Position()` 相同的值，差值为 `0 <= 0.3`，不会触发 `Seek`；仅当用户主动拖动滑块产生 `> 0.3s` 跳变时才会执行一次 `Seek`。
