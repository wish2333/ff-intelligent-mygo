# FF Intelligent（MyGo 原生桌面 UI + Agent 无头 CLI）

使用 **Go + MyGo** 原生 GPU 渲染重写的新一代 FFmpeg 批处理桌面工具：单二进制、零 WebView、零 CGO、支持 macOS / Windows 交叉编译，同时内建面向 AI Agent 与自动化脚本的无头 CLI。

## 界面截图

### 任务队列（批量管理、独立裁剪 / 独立配置角标与实时进度）
![任务队列](docs/screenshots/queue.png)

### 命令配置（分组联想参数、冲突防护与右侧固定实时命令校验）
![命令配置](docs/screenshots/config.png)

### 自定义命令与媒体信息探测器（`ffprobe` 结构化解析视图 & 原始 JSON 检索）
![媒体信息探测器](docs/screenshots/probe.png)

### 设置与环境体检（完整二进制路径、硬件编码器检测与 `pprof` 运行诊断）
![设置与环境体检](docs/screenshots/settings.png)

## 核心特性

- **批量任务队列**：虚拟滚动列表（支持拖拽重排）、原生文件拖放导入、多选批处理、断点暂停 / 恢复 / 停止、压缩体积对比与支持 `Cmd+F` 检索高亮的完整任务日志
- **单视频独立配置（全局基线 + 任务级覆写）**：保持全局默认配置作为批量基线的同时，支持为队列中单个视频单独保存**独立裁剪区间**或**独立转码 / 滤镜配置**，执行时自动合并且互不覆盖
- **独立浮窗视频预览**：原生 AVFoundation（macOS）/ Media Foundation（Windows）GPU 渲染播放，点击队列「预览」弹出独立浮窗（支持进度条、±5s 快进退、静音、倍速），并可一键跳转裁剪该视频
- **可视化视频裁剪**：裁剪选项卡默认折叠播放器以保持界面紧凑，按需展开后可拖动起止区间滑块或标记入点 / 出点；视频目标直接从当前任务队列选取，支持 `cut`（精确截取）与 `extract`（去片头片尾）以及 `-c copy` 无损裁剪
- **右侧固定实时命令与规则校验**：可拖拽调整宽度的 `ui.Split` 面板实时预览生成的 FFmpeg 命令，自动拦截常见参数冲突（如无损音频与音频码率、不同编码器专属预设、`copy` 与画面滤镜冲突等）
- **20+ 编码器与硬件加速感知**：覆盖 CPU（`libx264`、`libx265`、`libsvtav1`、`libvpx-vp9`）与 GPU 硬件编码（Apple VideoToolbox、NVIDIA NVENC、AMD AMF、Intel QSV），支持预设管理与自由输入自定义参数
- **画面滤镜与画幅转换**：裁剪、旋转、水印、倍速、音量调整、EBU R128 响度归一化（`loudnorm`）、横竖屏 6 模式互转（`H2V` / `V2H` 黑边 / 模糊 / 自定义背景图），并附带清晰的参数与互斥说明
- **效率工具与媒体探测**：目标体积（MB）反算推荐码率、15 秒短片试压样片、内置 `ffprobe` 媒体信息探测器（结构化解析容器 / 流类型 / 编码器 / 换算帧率，及支持 `Cmd+F` 的原始 JSON 视图）
- **音视频混流与多视频合并**：外挂音轨替换 / 混流、软封装 / 硬烧录字幕；多视频拼接（TS / Concat 协议 / `filter_complex`）及片头片尾追加
- **智能剪辑（Auto-Editor）**：集成 `auto-editor` 按静音 / 动态自动剪辑，实时预览命令并复用统一任务队列
- **原生桌面体验**：macOS 沉浸式标题栏与侧边栏毛玻璃（Vibrancy）、全局 `Cmd+K` 命令面板、防休眠（`Power.KeepAwake`）、队列完成系统通知、深浅 / 跟随系统主题、中英双语切换与 `pprof` 性能快照导出
- **面向 AI Agent 的无头 CLI**：同一二进制提供 `guide`、`schema`、`doctor`、`probe`、`build`、`run` 等无头子命令，统一 `--json` 信封输出，方便脚本与 AI Agent 直接编排调用

## 技术栈

| 层级 | 技术选型 |
|------|----------|
| 核心与界面 | Go 1.27+（见 `go.mod`）、[MyGo](https://github.com/egoist/mygo)（零 CGO、GPU 原生自绘：macOS Metal/CoreText，Windows Direct3D/Win32） |
| 视频播放 | `mygo/ui/video`（原生 AVFoundation / Media Foundation，零 CGO） |
| 媒体引擎 | FFmpeg / FFprobe（自动检测或手动指定路径），可选 `auto-editor` |
| CLI 与 Agent | 纯 Go 无头子命令，内建 JSON Schema 与统一结构化信封输出 |
| 构建与打包 | `CGO_ENABLED=0 go build`，纯 Go macOS `.app` 与 `.icns` 图标打包脚本（`scripts/build-macos-app.sh`） |

## 项目结构

```
ff-intelligent-mygo/
  cmd/ff-intelligent/          # 单二进制入口（默认启动 GUI，带子命令进入无头 CLI）
  internal/
    autoeditor/                # auto-editor 命令构建与进度解析
    cli/                       # 面向 Agent 的无头 CLI（guide / schema / doctor / probe / build / run）
    config/                    # 应用设置持久化（settings.json）
    ffmpeg/                    # FFmpeg 命令构建、参数冲突校验、编码器规格、环境检测与 ffprobe 探测
    model/                     # 核心数据模型（Task、TaskConfig、转码 / 滤镜 / 裁剪 / 合并 / 混流）
    preset/                    # 内置与自定义预设管理
    proc/                      # 跨平台进程组与暂停 / 恢复控制（零 CGO）
    queue/                     # 线程安全任务队列与持久化
    runner/                    # 并发调度池、实时进度 / ETA 解析、单任务配置合并
    uiapp/                     # MyGo 原生 UI（7 大页面、浮窗视频预览、Cmd+K 命令面板、无头 UI 测试）
  scripts/
    build-macos-app.sh         # 纯 Go 生成 macOS .app 应用包与 AppIcon.icns
  docs/
    mygo-tool-playbook.md      # 可复用的 Go + MyGo 原生小工具工程实战手册
    cli-agent-guide.md         # 面向 AI Agent 的无头 CLI 契约与调用指南
    references/                # 参考 Alma 架构的实践复盘与视频压制参数推荐表
    screenshots/               # 原生桌面 UI 实机截图
  postmortem/                  # 工程事故复盘库（001–006）
```

## 快速开始

### 环境要求

- Go 1.27+（与 `go.mod` 一致）
- FFmpeg 与 FFprobe（已加入系统 `PATH`，或在软件「设置」中手动指定路径）
- `auto-editor`（可选，仅「智能剪辑」功能需要）

### 开发与测试

```bash
# 运行全部单元测试（含无头 MyGo UI 测试与 CLI 契约测试）
go test -v -count=1 ./...

# 编译并启动原生桌面 GUI
CGO_ENABLED=0 go build -o bin/ff-intelligent ./cmd/ff-intelligent
./bin/ff-intelligent
```

### 跨平台构建与 macOS 应用打包

```bash
# 构建 macOS .app 应用包（darwin/arm64，零 CGO，自动签名 -> dist/FF Intelligent.app）
./scripts/build-macos-app.sh

# 在 macOS 上零 CGO 交叉编译 Windows 64 位单文件可执行程序
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o bin/ff-intelligent.exe ./cmd/ff-intelligent
```

## 面向 AI Agent 的无头 CLI

所有子命令均在无头模式下运行，不会拉起 GUI 窗口，并支持 `--json` 输出统一信封 `{ok, command, data, error, hints}`：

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

## 页面一览

| 页面 | 功能说明 |
|------|----------|
| **任务队列** | 导入与管理批量任务、拖拽重排、浮窗预览、单任务独立配置、实时进度 / ETA 与可搜索日志 |
| **命令配置** | 转码参数、滤镜与画幅、视频裁剪、目标体积反算与 15 秒试压，右侧固定实时 FFmpeg 命令与冲突校验 |
| **音视频混流** | 替换 / 混入外部音轨，支持软封装或硬烧录字幕 |
| **多视频合并** | 支持 TS / Concat 协议 / `filter_complex` 合并、片头片尾追加与拖拽排序 |
| **自定义命令** | 自动拆分输入 / 输出侧原始 FFmpeg 参数，内置 `ffprobe` 媒体信息探测器 |
| **智能剪辑** | 基于 `auto-editor` 的静音 / 动态自动剪辑与实时命令预览 |
| **设置** | 完整外部工具路径与硬件编码器体检、并发数、主题、中英双语、防休眠、系统通知与 `pprof` 诊断 |

## 相关文档

- [`docs/mygo-tool-playbook.md`](docs/mygo-tool-playbook.md) — 使用 Go + MyGo 构建原生小工具的完整实战手册与迁移避坑指南
- [`docs/references/alma-mygo-practice-retrospective.md`](docs/references/alma-mygo-practice-retrospective.md) — 参考 `yetone/alma` 架构后的分析、落地实践与复盘记录
- [`docs/cli-agent-guide.md`](docs/cli-agent-guide.md) — 面向 AI Agent 的无头 CLI 契约与调用指南
- [`docs/migration-guide.md`](docs/migration-guide.md) — 从 `ff-intelligent-neo` 迁移到 `ff-intelligent-mygo` 的详细对照说明
- [`postmortem/README.md`](postmortem/README.md) — 历史故障复盘库（001–006）

## 开源协议

本项目基于 **AGPL-3.0** 协议开源，详见 [LICENSE](LICENSE)。

## 致谢

本项目由 `ff-intelligent-neo` 演进而来，衷心感谢以下开源项目与社区资料：

- **[FFmpeg](https://github.com/FFmpeg/FFmpeg)**：音视频处理核心引擎（官方仓库镜像：https://git.ffmpeg.org/ffmpeg.git）
- **[auto-editor](https://github.com/WyattBlue/auto-editor)**：基于静音与动态检测的高效自动剪辑工具
- **[FFmpegFreeUI](https://github.com/Lake1059/FFmpegFreeUI)**：3FUI 是 ffmpeg 在 Windows 上的轻度专业交互外壳，收录大量参数，界面美观，交互友好。此项目面向国内使用环境，让普通人也能够轻松压制视频和转换格式。
- **[VidExtConcat](https://github.com/wish2333/VidExtConcat)**：用于快速裁剪与拼接视频片头片尾的图形界面工具项目，为本项目的裁剪与合并模式提供了重要参考。
- **[MyGo](https://github.com/egoist/mygo)**：纯 Go、零 CGO 的跨平台 GPU 原生 GUI 框架，驱动了本项目的桌面渲染、虚拟列表与原生视频播放。
- **[Alma](https://github.com/yetone/alma)**：本项目的 MyGo 细粒度响应式隔离、原生窗口体验与 `postmortem/` 工程复盘实践均深受其架构启发。
- **视频编码参数推荐参考**：默认预设与质量区间参考了知乎专栏《[视频压制参数推荐表](https://zhuanlan.zhihu.com/p/1919229481572340130)》（已整理归档于 [`docs/references/`](docs/references/)）。
