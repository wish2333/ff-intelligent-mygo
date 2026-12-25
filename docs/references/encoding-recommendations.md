# 音视频编码参数与画质推荐参考表

> **来源标注**
> - 主要参考来源：知乎专栏 [https://zhuanlan.zhihu.com/p/1919229481572340130](https://zhuanlan.zhihu.com/p/1919229481572340130)（终末诗视频压缩与编码器实测参数推荐）
> - 交叉核对来源：`ff-intelligent-neo` 历史选型数据（`frontend/src/data/encoders.ts`、`presets/default_presets.json`、`references/dev-archived/command_builder.md`）及 FFmpegFreeUI (3FUI) 公开编码器参数参考表
> - **抓取说明**：知乎专栏页面因反爬/登录限制（HTTP 403）未能直接自动抓取原帖内嵌对比图片；本文档当前收录的数值基于 `ff-intelligent-neo` 已落地选型表与公开转载摘要核对整理。如后续将原帖截图或正文保存至本地，可直接补充进本目录并同步校准。

本文档作为 `ff-intelligent-mygo` **默认参数**（`internal/ffmpeg/compat.go`）、**内置预设**（`internal/preset/preset.go`）与 **UI 参数说明文案**（`internal/uiapp/combo.go`）的统一基线。

---

## 1. 视频编码器推荐表

### 1.1 首选推荐（P0 · 日常压制主力）

| 编码器 | 类别 / 硬件 | 质量控制模式 | 推荐默认值 | 常用参考区间 | 肉眼无损参考 | 推荐速度档位 (`-preset`) | 适用场景与说明 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `libx265` | H.265 / CPU 软编 | `-crf` | **24** | 23 – 25 | 16 – 20 | `medium` / `slow` | 当前综合画质/体积比最佳，压制组首选；老旧设备解码支持略弱于 H.264 |
| `libsvtav1` | AV1 / CPU 软编 | `-crf` | **32** | 32 – 34 | 16 – 24 | `6`（归档可选 `4`） | Intel 主导的多线程 AV1 开源编码器，压缩率极高；4K 压制建议 16GB+ 内存 |
| `av1_nvenc` | AV1 / NVIDIA GPU | `-cq` | **36** | 32 – 36 | 16 – 26 | `p6` / `p7` | RTX 40 系开始支持，RTX 50 系（第 9 代 NVENC）表现可与 `libsvtav1` 持平甚至超越；CQ=36 为通用高性价比甜点（不适合原本就模糊的片源） |
| `copy` | 直接拷贝视频流 | — | — | — | — | — | 无损换封装（Remux），秒级完成，零画质损失 |
| `none` | 禁用视频流 (`-vn`) | — | — | — | — | — | 仅提取或转换纯音频时使用 |

### 1.2 次选推荐（P1 · 兼容 / 平台硬编 / 网页流）

| 编码器 | 类别 / 硬件 | 质量控制模式 | 推荐默认值 | 常用参考区间 | 推荐速度档位 (`-preset`) | 适用场景与说明 |
| --- | --- | --- | --- | --- | --- | --- |
| `libx264` | H.264 / CPU 软编 | `-crf` | **23** | 20 – 23 | `medium` / `slow` | 兼容性最好，几乎所有播放器与移动设备均可硬解；压缩率已落后于 H.265/AV1 |
| `hevc_nvenc` | H.265 / NVIDIA GPU | `-cq` | **28** | 26 – 28 | `p6` / `p7` | 速度极快，压缩率弱于 `libx265`，但足够满足日常快速压制需求 |
| `h264_nvenc` | H.264 / NVIDIA GPU | `-cq` | **28** | 24 – 28 | `p6` / `p7` | 适合追求极速且需要 H.264 兼容性的临时转码，压缩率明显弱于软编 |
| `h264_videotoolbox` | H.264 / Apple GPU | `-q:v` | **65** | 60 – 75 | 不支持 `-preset` | macOS Apple Silicon / Intel 硬件加速；注意 `-q:v` 范围 1–100 且**数值越大画质越高** |
| `hevc_videotoolbox` | H.265 / Apple GPU | `-q:v` | **65** | 60 – 75 | 不支持 `-preset` | macOS 硬件加速 H.265，兼顾速度与体积；同样遵循数值越大画质越高 |
| `av1_qsv` | AV1 / Intel GPU | `-qp` / `global_quality` | **32** | 32 – 34 | `medium` | Intel Arc 独显及 Core Ultra 100+ 核显支持 |
| `libvpx-vp9` | VP9 / CPU 软编 | `-crf`（需配 `-b:v 0`） | **31** | 28 – 32 | 不支持 `-preset` | 压缩率强于 H.264、弱于 H.265；适合 `.webm` 网页流媒体 |

### 1.3 谨慎使用 / 仅应急转码（P2）

| 编码器 | 类别 / 硬件 | 质量控制模式 | 推荐默认值 | 适用场景与避坑提示 |
| --- | --- | --- | --- | --- |
| `hevc_qsv` | H.265 / Intel GPU | `-qp` | **30** | Intel Quick Sync H.265，可用于日常快速转码 |
| `h264_qsv` | H.264 / Intel GPU | `-qp` | **28** | 仅建议在只需快速转码、不追求体积压缩时使用 |
| `hevc_amf` | H.265 / AMD GPU | `-qp` | **32** | AMD 硬件 H.265，压缩效率一般，不推荐日常归档 |
| `h264_amf` | H.264 / AMD GPU | `-qp` | **34** | AMD 硬件 H.264，画质与体积比明显落后，不推荐日常使用 |

---

## 2. 音频编码器与码率推荐表

| 编码器 | 优先级 | 推荐码率 (`-b:a`) | 适用封装 | 说明 |
| --- | --- | --- | --- | --- |
| `aac` | P0 | **192k**（社交轻量化可选 `128k`） | `.mp4` / `.m4a` / `.mov` | 通用兼容性最佳，日常视频首选 |
| `libopus` | P0 | **128k**（高音质 `192k`） | `.mkv` / `.webm` / `.opus` | 同码率下音质最高，128k 即可达到极佳听感 |
| `libmp3lame` | P1 | **320k** | `.mp3` | 仅用于兼容老旧播放设备或纯 MP3 需求 |
| `flac` | P1 | 无损（**禁用 `-b:a`**） | `.flac` / `.mkv` | 无损压缩音频归档，传入码率参数会被自动忽略 |
| `alac` | P2 | 无损（**禁用 `-b:a`**） | `.m4a` / `.mov` | Apple 生态无损音频 |
| `pcm_s16le` | P2 | 无损（**禁用 `-b:a`**） | `.wav` | 未压缩 WAV 音频，适合后期剪辑导入 |
| `copy` / `none` | P0 | — | 任意 | 直接拷贝原音轨 / 去除音轨 (`-an`) |

---

## 3. 核心压制原则（用于 UI 提示与用户说明）

1. **不同编码器的质量数值不可直接横向比较**：例如 `libx264` 的 `CRF 23`、`libx265` 的 `CRF 24`、`libsvtav1` 的 `CRF 32` 与 `av1_nvenc` 的 `CQ 36` 处于相近的日常视觉画质区间；而 Apple VideoToolbox 的 `-q:v` 方向相反（1–100，**越大越好**）。
2. **软编（CPU）与硬编（GPU）的本质区别**：硬件加速不是“显卡帮 CPU 算”，而是调用显卡内置的固定编码电路。显卡速度快但同画质下体积通常大于 CPU 软编；且显卡编码算力充裕，**建议直接选较高的速度档位**（如 NVENC 选 `p6` / `p7`）。
3. **已被强压缩过的视频几乎无法二次压小**：从流媒体平台下载或已由压制组精压过的成片，在保持肉眼画质的前提下很难靠简单重编码继续大幅缩减体积。
4. **像素格式 `pix_fmt` 选择**：
   - `yuv420p`（8-bit）：全平台播放器/手机兼容性最高，适合 H.264 和通用分享。
   - `yuv420p10le`（10-bit）：有效减少暗部色带（Banding）并提升压制效率，适合 `libx265` / `libsvtav1` 归档。
5. **AV1 的细节取舍**：AV1 在极低码率下压缩效率极高，但存在轻微纹理涂抹特征；日常观影和个人存档几乎无感，若追求逐帧保留胶片颗粒，优先选择 `libx265`。

---

## 4. 在 `ff-intelligent-mygo` 中的落地映射

| 内置预设 ID | 预设名称 | 视频编码 / 质量 | 速度档位 / 像素格式 | 音频编码 / 码率 | 封装 |
| --- | --- | --- | --- | --- | --- |
| `builtin-hevc-compact` | H.265 推荐均衡 (CRF 24) | `libx265` / CRF `24` | `medium` / `yuv420p` | `aac` / `192k` | `.mp4` |
| `builtin-h264-balanced` | H.264 通用兼容 (CRF 23) | `libx264` / CRF `23` | `medium` / `yuv420p` | `aac` / `192k` | `.mp4` |
| `builtin-av1-compact` | AV1 高压缩归档 (CRF 32) | `libsvtav1` / CRF `32` | `6` / `yuv420p10le` | `libopus` / `128k` | `.mkv` |
| `builtin-remux-mp4` | 无损换封装 Remux (.mp4) | `copy` | — | `copy` | `.mp4` |
| `builtin-social-720p` | 社交小体积 720p (CRF 26) | `libx264` / CRF `26` | `medium` / `yuv420p` + 720p 防放大 | `aac` / `128k` | `.mp4` |
| `builtin-audio-m4a` | 提取 AAC 音频 (.m4a) | `none` | — | `aac` / `192k` | `.m4a` |
| `builtin-audio-mp3` | 提取高音质 MP3 (.mp3) | `none` | — | `libmp3lame` / `320k` | `.mp3` |
| `builtin-gif-compact` | 视频转 GIF (15fps) | 默认 GIF | 15fps + 640x360 防放大 | `none` | `.gif` |
