# 参考 `yetone/alma` 的 MyGo 原生 UIUX 工程实践复盘

本文档记录 `ff-intelligent-mygo` 在参考开源项目 `yetone/alma`（Go + MyGo 纯原生 GPU 自绘桌面端）后，从**技术栈分析 → 三批改造落地 → 真实运行踩坑与交互复盘**的完整闭环，供后续基于 MyGo 开发桌面小工具直接复用。

---

## 一、参考源分析：从 `yetone/alma` 学到了什么

在拆解 `yetone/alma` 的桌面端架构与组件库用法时，最值得借鉴的不是“堆砌更多页面”，而是它在**性能边界、原生桌面感、组件复用与工程防线**上的四个核心取舍：

1. **细粒度响应式隔离（Signal Granularity）**
   - 高频变化的数据（如压制进度、帧率、实时流式输出）必须绑定到局部 Signal，绝不能触发全局 `Revision` 或整棵列表树重建。
2. **优先使用 MyGo 一等原生组件，而非手搓简化版**
   - 分栏工作台用 `ui.Split`（支持拖拽调宽、双击重置、折叠），通知用 `ui.ToastViewport` + `ui.Context.ToastAction`，全局快捷操作用 `ui/command`（`Cmd+K` 命令面板），长列表用 `ui.List`（虚拟滚动 + `.Reorder` 拖拽重排），大文本搜索用 `ui.FindBar` + `ui.TextHighlight`，原生视窗用 `ui.Dialog` 浮层与 `TitleBarHiddenInset` + `VibrancySidebar`。
3. **内置运行时诊断能力（`pprof`）**
   - 纯 Go 桌面端天然自带 `runtime.ReadMemStats` 与 `runtime/pprof`，在设置页直接暴露内存/协程指标与一键导出 `.pprof` / goroutine 堆栈，排查长时压制内存泄漏成本极低。
4. **`postmortem/` 事故复盘约束**
   - 将真实踩过的并发、打包、跨平台与响应式坑沉淀为编号复盘文档，并在 `AGENTS.md` 中设为改前必读，避免人与 AI 重复踩坑。

---

## 二、分批落地实践（Batch 1 → Batch 3）

### 第一批：高频性能隔离 + 工作台效率 + 工程防线（`bb8ccb3`）

- **单任务进度 Signal 隔离**：`runner.Manager` 拆分 `SetProgressHook` 与 `SetLogHook`，`AppState` 维护 `progressSignals map[string]*ui.Signal[model.TaskProgress]`，进度条刷新零全局重建。
- **右侧固定命令校验栏**：命令配置页升级为 `ui.Split`，左侧表单与右侧实时 FFmpeg 命令/冲突检查并排可见，支持拖动分隔条与一键收起。
- **原生通知与全局命令面板**：全应用 7 页迁移至 `ui.ToastViewport`；新增 `Cmd+K / Ctrl+K` 命令面板（切页、套预设、开/停队列、切主题与语言）。
- **事故复盘库**：建立 `postmortem/001`–`004` 并在 `AGENTS.md` 中强制关联。

### 第二批：大队列扩展性 + 搜索高亮 + 诊断 + macOS 原生质感（`2d27a57`）

- **虚拟滚动与子集安全拖拽重排**：任务队列与多视频合并列表升级为 `ui.List` + `.Reorder`；`queue.ReorderByIDs` 仅重排当前筛选可见子集，不破坏被隐藏任务的槽位。
- **全文可搜索日志与 `ffprobe` JSON**：日志抽屉与原始 JSON 视口接入 `ui.FindBar` + `ui.TextHighlight` + `Cmd+F`。
- **运行时诊断卡片**：实时展示 `HeapAlloc / Sys / Goroutines / GC`，支持一键导出 Heap `.pprof` 与 Goroutine `.txt` 并在 Finder 定位。
- **macOS 沉浸式窗口**：启用 `TitleBarHiddenInset` + `VibrancySidebar` + `.DragWindow()`，非毛玻璃平台和无头测试自动降级为纯色背景。

### 第三批：原生 GPU 视频预览、浮窗交互与单任务独立配置（`de85c75` / `9195065`）

- 接入 `github.com/egoist/mygo/ui/video`（macOS AVFoundation / Windows Media Foundation，零 CGO）与 `ui.RangeSlider` 双柄裁剪条，遇到原生解码器不支持的封装时自动回退至 `ffprobe` 时长探测。
- 播放器拆分为独立 `ui.Dialog` 浮窗与裁剪页默认折叠的内联工作台；控制栏改用 `ui.Button(func() string)` 原地更新，消除 250ms 播放头 tick 销毁按钮导致的点击偶发失灵（见 `postmortem/006`）。
- 落地 `Task.HasCustomClip` 与 `Task.HasCustomConfig` 分层覆写，支持对队列中单个视频单独保存独立裁剪区间或完整独立转码/滤镜配置。

---

## 三、开发期实踩 API 陷阱速查表

| 场景 | 踩坑表现 | 正确用法（MyGo `v1.0.0-beta.16`） |
| --- | --- | --- |
| 派生切片给 `ui.List` | `ui.NewMemo` 编译报错 `[]T does not satisfy comparable` | 使用 `ui.NewMemoFunc(fn, slices.Equal[[]T])`，并在行结构体中带入 `Rev int` 以响应行内状态变化 |
| 双向同步（播放器 ↔ 滑块） | `ui.Effect` 内调用 `player.Position()` 订阅了 `p.pos`，导致每 0.5–1 秒被拉回起点循环 | 必须用 `ui.Watch(sourceFn, applyFn)`，仅追踪 `sourceFn`，`applyFn` 非追踪执行（见 `postmortem/005`） |
| 高频信号包裹交互按钮 | 控制栏 `ui.Dynamic` 读取 `player.Position()`，每 250ms 重建整行按钮导致点击 50–70% 失灵 | 按钮只建一次，文字变更用 `ui.Button(func() string)`，高频时间显示收敛到局部 `ui.Text(func() string)`（见 `postmortem/006`） |
| `ui.Timeline` 选型误区 | 以为 `ui.Timeline` 是视频时间轴控件 | `ui.Timeline` 是类 GSAP 的动画补间时间轴；视频播放进度用 `ui.Slider`，起止裁剪区间用 `ui.RangeSlider` |
| 样式常量命名 | `s.WrapNormal`、`s.OverflowHidden` 未定义 | 换行用 `s.Wrap(true)`，裁剪溢出用 `s.Overflow(s.Clip)` |
| 虚拟列表嵌套 | 把 `ui.List` 放进外层 `ui.ScrollView` 会导致无法虚拟化或高度塌陷 | 含 `ui.List` 或 `ui.Split` 的页面须独占主内容区高度（`s.Height(s.Fill)` + `s.Grow(1)` + `s.MinHeight(0)`） |
| UI 单元测试污染 | 多次跑 `go test` 往本机 `~/.config` / `Application Support` 累积测试任务，虚拟列表只渲染顶部几行导致后续用例断言不到末尾行 | 在所有 UI 测试开头调用 `t.Setenv("HOME", t.TempDir())` 与 `t.Setenv("XDG_CONFIG_HOME", tmp)` 做彻底隔离 |

---

## 四、真实使用后的 UX 复盘与架构演进

第三批跑起来真实体验后，暴露出三个比“功能有没有”更关键的体验与架构问题，直接驱动了后续修正：

1. **重控件不该常驻挤压主表单 → 独立浮窗 + 默认折叠**
   - 队列里的「预览」以独立浮窗（`ui.Dialog`）弹出，看完即关（`Esc`/点背景关闭），不打断当前页面上下文。
   - 「视频裁剪」选项卡里的内联预览默认折叠，点击展开后再渲染播放器，避免未裁剪时占用大片垂直空间。
2. **输入来源要贴合业务闭环 → 裁剪只选队列中视频**
   - 裁剪页用「打开外部文件」选一个不在队列里的视频做选段，在批量转码工作流里没有实际落点；改为直接从**当前任务队列**选择目标视频，选完即可写回该任务。
3. **从“纯全局配置”迈向“全局默认 + 单任务独立覆盖（Per-Task Override）”**
   - 批量导入多个视频后，常见真实诉求是：**共用同一套转码/封装预设，但每个视频有各自独立的裁剪区间（甚至个别视频有独立的滤镜或分辨率）**。
   - 架构上已通过 `Task.HasCustomClip` / `Task.HasCustomConfig` 实现三层合并（截至 2026-12-25 已全量落地）：
     - 普通任务 → 启动时继承当前全局配置（保持批量效率）。
     - 已保存独立裁剪的任务（`HasCustomClip`） → 继承全局转码/滤镜，保留自身 `ClipConfig`。
     - 已保存独立配置的任务（`HasCustomConfig`） → 通过队列行「配置」入口进入独立编辑横幅，启动时完整保留该任务自己的转码、滤镜与裁剪配置，且不污染全局表单。
