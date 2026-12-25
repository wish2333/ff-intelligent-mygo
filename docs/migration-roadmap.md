# 迁移路线图（ff-intelligent-neo v2.2.6 -> ff-intelligent-mygo）

## 阶段 0：探针与骨架（当前已完成）
- [x] `go.mod` 锁定 `mygo@v1.0.0-beta.16`
- [x] `internal/model`：核心数据结构与 6 态任务状态机（对齐 `StateMachine.md`）
- [x] `internal/proc`：Unix `SIGSTOP`/`SIGCONT` 与 Windows 无 cgo `ntdll` 进程控制
- [x] `internal/ffmpeg`：FFmpeg/ffprobe 探测、硬件编码器扫描、媒体探测、基础命令构建与校验
- [x] `internal/queue`、`internal/runner`、`internal/preset`、`internal/config` 骨架
- [x] `internal/cli`：面向 Agent 的 `guide` / `schema` / `doctor` / `probe` / `build` / `run` / `preset`
- [x] `internal/uiapp`：阶段 0 原生 UI 探针（中文/IME 输入、原生 `OnFileDrop`、深浅主题切换、实时命令预览）

## 阶段 1：核心引擎 100% 业务对齐（已完成）
- [x] 完整迁移 `core/command_builder.py`（全量校验规则、优先级滤镜链、水印叠加、横竖屏转换 6 模式、音视频混流/字幕软硬压、多视频合并 `ts_concat`/`concat_protocol`/`filter_complex`、片头片尾、自定义参数输入输出拆分、输出路径防穿越）
- [x] 完整迁移 `core/auto_editor_runner.py`（输入校验、31 项参数构建、路径生成、`--progress machine` 进度解析、`NO_COLOR=1` 执行器）
- [x] 将 `ff-intelligent-neo/test/test_backend_phase1_6.py` 核心用例（BE-01~09、BC-01~31、PP-01~10、OP-01~08）与 FFmpeg 黄金用例迁为 `go test`
- [x] CLI 扩展：新增 `merge`、`avsmix`、`auto-cut` 子命令，并在 `build`/`run` 开放滤镜、水印、横竖屏与自定义参数，同步更新 `guide` 与 `schema`

## 阶段 2：核心闭环原生 UI（MVP，已完成）
- [x] 并发任务调度器 `internal/runner/manager.go`（Worker Pool 并发控制、单任务与批量启动/暂停/恢复/停止/重试/重置、事件回调驱动 UI 刷新）
- [x] 主框架：`Sidebar` + 多页路由 + `i18n`（中英双语即时切换）+ 浅色/深色/跟随系统主题持久化
- [x] `TaskQueue` 页：文件拖拽与系统文件选择、任务卡片实时进度条、暂停/恢复/停止/重试/重置、内联日志面板
- [x] `CommandConfig` 页：预设加载 + 转码 / 滤镜与画幅 / 视频裁剪三标签页表单 + 实时命令预览与校验
- [x] `Settings` 页：FFmpeg/ffprobe/Auto-Editor 路径配置、环境重检、最大并发数、默认输出目录、语言与主题保存
- [x] `ui.NewTester` 无头多页导航、子标签页与中英语言切换回归测试

## 阶段 3：完整功能与原生增强（已完成）
- [x] `AudioSubtitle`（音视频混流/字幕软硬压）、`Merge`（拖入+上下重排+片头片尾+3种合并模式）、`CustomCommand`（自定义参数智能拆分）、`AutoCut`（Auto-Editor 自动剪辑与队列执行）全部 4 个页面
- [x] 原生桌面增强：压制运行期自动防休眠（`mygo.Power.KeepAwake` + 状态栏提示）、队列完成原生系统通知（`mygo.NewNotification`）、设置页可开关
- [x] 修复导入文件闪退 Bug：统一经 `ui.Context.Post` 将文件对话框、`ffprobe` 探测与并发调度器回调封送回 UI 主线程，消除跨协程读写 Signal 引发的崩溃
- [x] `ui.NewTester` 7 页全链路导航、文件导入主线程安全、合并重排与中英切换回归测试
