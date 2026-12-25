package uiapp

import (
	"runtime"
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComboOption represents a single selectable item inside a GroupedCombo.
type ComboOption struct {
	Value string
	Label string
	Desc  string
}

// ComboGroup groups related ComboOptions under a visual category header.
type ComboGroup struct {
	Title   string
	Options []ComboOption
}

// GroupedComboOptions customizes GroupedCombo behavior.
type GroupedComboOptions struct {
	Placeholder string
	Disabled    bool
	OnSelect    func(value string)
	EmptyHint   string
}

// GroupedCombo renders a native editable combobox with category dividers,
// real-time substring filtering across value/label/desc, keyboard navigation,
// and full free-text input support (never locking users to an exhaustive list).
func GroupedCombo(sig *ui.Signal[string], groups []ComboGroup, opts GroupedComboOptions) {
	cb := ui.ComboboxBase(sig)
	cb.Input.AutoComplete(ui.AutoCompleteList)
	if opts.Placeholder != "" {
		cb.Input.Placeholder(opts.Placeholder)
	}
	if opts.Disabled {
		cb.Input.Disabled(true)
	}

	inputBg := s.Palette.Surface
	if opts.Disabled {
		inputBg = colNeutralBg
	}
	cb.Input.Style(
		s.Width(s.Fill),
		s.PaddingX(10),
		s.PaddingY(6),
		s.Radius(8),
		s.BorderWidth(1),
		s.BorderStyle(s.Solid),
		s.BorderColor(s.Palette.Border),
		s.Background(inputBg),
		s.FontSize(13),
		s.TextColor(s.Palette.Text),
		s.Focused(s.BorderColor(s.Palette.Accent)),
	)

	if opts.Disabled {
		return
	}

	cb.Popup(func(panel ui.Element) {
		panel.Style(
			s.Padding(6),
			s.Gap(2),
			s.Radius(10),
			s.BorderWidth(1),
			s.BorderStyle(s.Solid),
			s.BorderColor(s.Palette.BorderStrong),
			s.Background(s.Palette.Surface),
			s.MaxHeight(300),
			s.MinWidth(220),
			s.Overflow(s.Scroll),
		)

		ui.Dynamic(func() {
			q := strings.ToLower(strings.TrimSpace(cb.Filter()))
			renderedGroups := 0

			for _, g := range groups {
				var matched []ComboOption
				for _, opt := range g.Options {
					if q == "" ||
						strings.Contains(strings.ToLower(opt.Value), q) ||
						strings.Contains(strings.ToLower(opt.Label), q) ||
						strings.Contains(strings.ToLower(opt.Desc), q) {
						matched = append(matched, opt)
					}
				}
				if len(matched) == 0 {
					continue
				}

				if renderedGroups > 0 {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(1),
						s.Background(s.Palette.Border),
						s.MarginY(4),
					)
				}
				renderedGroups++

				if g.Title != "" {
					ui.Text(g.Title).Style(
						s.FontSize(10),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.TextMuted),
						s.PaddingX(8),
						s.PaddingY(3),
					)
				}

				for _, opt := range matched {
					o := opt
					display := o.Label
					if display == "" {
						display = o.Value
					}
					item := cb.Item(o.Value).Style(
						s.Width(s.Fill),
						s.PaddingX(8),
						s.PaddingY(6),
						s.Radius(6),
						s.Cursor(s.CursorPointer),
						s.Checked(s.Background(s.Palette.Selection)),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					)
					if opts.OnSelect != nil {
						item.OnClick(func() {
							opts.OnSelect(o.Value)
						})
					}
					item.Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Text(display).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
								if o.Label != "" && o.Label != o.Value && o.Value != "" {
									ui.Text(o.Value).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
								}
							})
							if o.Desc != "" {
								ui.Text(o.Desc).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
							}
						})
					})
				}
			}
		})

		cb.Empty(func() {
			hint := opts.EmptyHint
			if hint == "" {
				hint = "将直接使用自定义参数值"
			}
			ui.Column().Style(s.Padding(8), s.Gap(2)).Children(func() {
				ui.Text(hint).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

// videoCodecGroups returns platform-aware grouped video encoders.
func videoCodecGroups(st *AppState) []ComboGroup {
	var hw []ComboOption
	if runtime.GOOS == "darwin" {
		hw = []ComboOption{
			{Value: "hevc_videotoolbox", Label: "H.265 / HEVC (VideoToolbox)", Desc: st.T("macOS 硬件加速推荐，体积更小（-q:v 65）", "macOS HW HEVC (-q:v 65)")},
			{Value: "h264_videotoolbox", Label: "H.264 (Apple VideoToolbox)", Desc: st.T("macOS 硬件加速，兼容性最好（-q:v 65）", "macOS HW H.264 (-q:v 65)")},
		}
	} else {
		hw = []ComboOption{
			{Value: "av1_nvenc", Label: "AV1 (NVIDIA NVENC · 首选推荐)", Desc: st.T("RTX 40/50 系强烈推荐，CQ 36 兼顾画质与极限压缩", "RTX 40/50 recommended, CQ 36")},
			{Value: "hevc_nvenc", Label: "H.265 (NVIDIA NVENC)", Desc: st.T("N卡日常硬件加速，推荐 CQ 26–28", "NVIDIA HW HEVC, CQ 26-28")},
			{Value: "av1_qsv", Label: "AV1 (Intel QSV)", Desc: st.T("Intel Arc / Ultra 硬件 AV1，推荐 QP 32", "Intel Arc AV1, QP 32")},
			{Value: "hevc_qsv", Label: "H.265 (Intel QSV)", Desc: st.T("Intel 核显/独显 HEVC，推荐 QP 30", "Intel QSV HEVC, QP 30")},
			{Value: "h264_nvenc", Label: "H.264 (NVIDIA NVENC)", Desc: st.T("快速兼容转码（压缩率弱于软编），CQ 28", "Fast H.264 transcode, CQ 28")},
			{Value: "h264_qsv", Label: "H.264 (Intel QSV)", Desc: st.T("仅建议应急快速转码，QP 28", "Quick transcode only, QP 28")},
			{Value: "hevc_amf", Label: "H.265 (AMD AMF)", Desc: st.T("A卡硬件 HEVC（日常归档不推荐），QP 32", "AMD HW HEVC, QP 32")},
			{Value: "h264_amf", Label: "H.264 (AMD AMF)", Desc: st.T("A卡硬件 H.264（不推荐日常使用），QP 34", "AMD HW H.264, QP 34")},
		}
	}

	return []ComboGroup{
		{
			Title: st.T("软件编码（画质与压缩率首选）", "SOFTWARE ENCODERS (RECOMMENDED)"),
			Options: []ComboOption{
				{Value: "libx265", Label: "H.265 / HEVC (x265 · 首选)", Desc: st.T("综合最佳选择，压制组首选；推荐 CRF 23–25（默认 24）", "Best quality/size balance, CRF 23-25")},
				{Value: "libsvtav1", Label: "AV1 (SVT-AV1 · 高压缩)", Desc: st.T("多线程开源 AV1，压缩率极高；推荐 CRF 32–34（默认 32）", "High-efficiency open AV1, CRF 32-34")},
				{Value: "libx264", Label: "H.264 / AVC (x264 · 最兼容)", Desc: st.T("全设备兼容性最佳；推荐 CRF 20–23（默认 23）", "Best compatibility, CRF 20-23")},
				{Value: "libvpx-vp9", Label: "VP9 (WebM)", Desc: st.T("强于 H.264 弱于 H.265，适合网页流媒体；推荐 CRF 31", "Web-friendly streaming, CRF 31")},
			},
		},
		{
			Title:   st.T("硬件加速（当前平台）", "HARDWARE ACCELERATED"),
			Options: hw,
		},
		{
			Title: st.T("无损直出与禁用", "COPY & DISABLE"),
			Options: []ComboOption{
				{Value: "copy", Label: st.T("直接拷贝视频流 (不重编码)", "Copy video stream"), Desc: st.T("秒级无损换封装，跳过画质与滤镜", "Lossless remux, skips re-encode")},
				{Value: "none", Label: st.T("禁用视频轨道 (-vn)", "Disable video (-vn)"), Desc: st.T("仅导出纯音频时使用", "Audio-only extraction")},
			},
		},
	}
}

func audioCodecGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("常用有损编码", "LOSSY AUDIO"),
			Options: []ComboOption{
				{Value: "aac", Label: "AAC (首选)", Desc: st.T("MP4/MOV 最佳兼容，推荐 192k（社交可选 128k）", "Standard for MP4/MOV, 192k recommended")},
				{Value: "libopus", Label: "Opus (libopus)", Desc: st.T("同码率音质最佳，128k 即可达极佳听感（MKV/WebM）", "Best quality per bit, 128k recommended")},
				{Value: "libmp3lame", Label: "MP3 (LAME)", Desc: st.T("老旧设备通用格式，推荐 320k", "Universal legacy audio, 320k recommended")},
			},
		},
		{
			Title: st.T("无损音频编码", "LOSSLESS AUDIO"),
			Options: []ComboOption{
				{Value: "flac", Label: "FLAC", Desc: st.T("无损压缩归档", "Lossless compressed")},
				{Value: "alac", Label: "ALAC (Apple Lossless)", Desc: st.T("Apple 生态无损音频", "Apple lossless")},
			},
		},
		{
			Title: st.T("直出与静音", "COPY & MUTE"),
			Options: []ComboOption{
				{Value: "copy", Label: st.T("直接拷贝音频流", "Copy audio stream"), Desc: st.T("无损保留原始音轨", "Keep original audio")},
				{Value: "none", Label: st.T("移除音频轨道 (-an)", "Mute / Remove audio (-an)"), Desc: st.T("生成无声视频或 GIF", "Silent output")},
			},
		},
	}
}

func outputExtGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("通用视频封装", "VIDEO CONTAINERS"),
			Options: []ComboOption{
				{Value: ".mp4", Label: ".mp4", Desc: st.T("全平台最通用", "Universal compatibility")},
				{Value: ".mkv", Label: ".mkv", Desc: st.T("支持多音轨/软字幕/几乎所有编码", "Flexible multi-track")},
				{Value: ".mov", Label: ".mov", Desc: st.T("macOS / 剪辑软件友好", "Apple & NLE friendly")},
				{Value: ".webm", Label: ".webm", Desc: st.T("VP9 / AV1 + Opus 网页封装", "Web streaming")},
			},
		},
		{
			Title: st.T("纯音频封装", "AUDIO CONTAINERS"),
			Options: []ComboOption{
				{Value: ".m4a", Label: ".m4a", Desc: st.T("AAC / ALAC 音频", "AAC / ALAC audio")},
				{Value: ".mp3", Label: ".mp3", Desc: st.T("通用 MP3 音频", "Standard MP3")},
				{Value: ".flac", Label: ".flac", Desc: st.T("无损音频", "Lossless audio")},
				{Value: ".wav", Label: ".wav", Desc: st.T("未压缩 PCM 音频", "Uncompressed PCM")},
			},
		},
		{
			Title: st.T("动图与特效", "ANIMATED"),
			Options: []ComboOption{
				{Value: ".gif", Label: ".gif", Desc: st.T("动图表情/演示片段", "Animated GIF")},
			},
		},
	}
}

func qualityModeGroupsForCodec(st *AppState, codec string) []ComboGroup {
	spec, hasSpec := ffmpeg.GetVideoCodecSpec(codec)
	all := []ComboOption{
		{Value: "crf", Label: "CRF (-crf)", Desc: st.T("x264 / x265 / SVT-AV1 / VP9 推荐（越小画质越高）", "Best for x264/x265/AV1/VP9 (lower = better)")},
		{Value: "cq", Label: "CQ (-cq)", Desc: st.T("NVIDIA NVENC 硬件恒定质量（越小画质越高）", "NVIDIA NVENC constant quality")},
		{Value: "qp", Label: "QP (-qp)", Desc: st.T("固定量化参数（QSV / AMF / NVENC 通用）", "Constant quantizer (QSV/AMF/NVENC)")},
		{Value: "q", Label: "Q (-q:v)", Desc: st.T("Apple VideoToolbox 专用（1–100，越大画质越高）", "Apple VideoToolbox (1-100, higher = better)")},
	}

	var opts []ComboOption
	if hasSpec {
		for _, o := range all {
			for _, sup := range spec.SupportedQualityModes {
				if o.Value == sup {
					opts = append(opts, o)
					break
				}
			}
		}
	} else {
		opts = all
	}

	return []ComboGroup{
		{
			Title:   st.T("当前编码器支持的恒定质量模式", "SUPPORTED QUALITY MODES"),
			Options: opts,
		},
		{
			Title: st.T("关闭恒定质量", "DISABLE"),
			Options: []ComboOption{
				{Value: "", Label: st.T("不使用（改用目标视频码率）", "None (use video bitrate)")},
			},
		},
	}
}

func speedPresetGroupsForCodec(st *AppState, codec string) []ComboGroup {
	spec, hasSpec := ffmpeg.GetVideoCodecSpec(codec)
	if hasSpec {
		switch spec.PresetKind {
		case "nvenc":
			return []ComboGroup{
				{
					Title: st.T("NVENC 速度档位（显卡算力充裕，推荐选 p6/p7）", "NVENC PRESETS (p6/p7 RECOMMENDED)"),
					Options: []ComboOption{
						{Value: "p7", Label: "p7", Desc: st.T("最高压缩效率与画质（显卡推荐）", "Highest quality & compression")},
						{Value: "p6", Label: "p6", Desc: st.T("高画质推荐（默认）", "High quality (default)")},
						{Value: "p5", Label: "p5", Desc: st.T("较高质量，速度较快", "Good quality, fast")},
						{Value: "p4", Label: "p4", Desc: st.T("均衡档位", "Balanced")},
						{Value: "p3", Label: "p3", Desc: st.T("偏快", "Fast")},
						{Value: "p2", Label: "p2", Desc: st.T("很快", "Faster")},
						{Value: "p1", Label: "p1", Desc: st.T("最快速度，低延迟", "Fastest, lowest quality")},
					},
				},
			}
		case "svtav1":
			return []ComboGroup{
				{
					Title: st.T("SVT-AV1 速度档位 (0 最慢最高画质 → 13 最快)", "SVT-AV1 PRESETS (0 SLOWEST → 13 FASTEST)"),
					Options: []ComboOption{
						{Value: "4", Label: "4", Desc: st.T("高压缩归档（较慢）", "High compression archival")},
						{Value: "6", Label: "6", Desc: st.T("日常推荐均衡档", "Recommended sweet spot")},
						{Value: "8", Label: "8", Desc: st.T("较快编码，体积略大", "Fast encoding")},
						{Value: "10", Label: "10", Desc: st.T("快速预览压制", "Very fast preview")},
					},
				},
			}
		}
	}

	return []ComboGroup{
		{
			Title: st.T("快速优先（体积略大）", "FASTER"),
			Options: []ComboOption{
				{Value: "ultrafast", Label: "ultrafast", Desc: st.T("最快速度，压缩率最低", "Fastest encoding")},
				{Value: "veryfast", Label: "veryfast", Desc: st.T("快速预览/直播推流常用", "Fast with decent ratio")},
				{Value: "fast", Label: "fast", Desc: st.T("兼顾速度与体积", "Slightly faster than medium")},
			},
		},
		{
			Title: st.T("均衡与高压缩（推荐）", "BALANCED & COMPACT"),
			Options: []ComboOption{
				{Value: "medium", Label: "medium", Desc: st.T("FFmpeg 默认平衡点", "Default balanced preset")},
				{Value: "slow", Label: "slow", Desc: st.T("同画质下体积更小，推荐归档", "Better compression for archival")},
				{Value: "slower", Label: "slower", Desc: st.T("高压缩率，耗时较长", "High compression")},
				{Value: "veryslow", Label: "veryslow", Desc: st.T("极限压缩率", "Maximum compression")},
			},
		},
	}
}

func rotateGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("画面旋转（与横竖屏转换互斥）", "VIDEO ROTATION"),
			Options: []ComboOption{
				{Value: "", Label: st.T("不旋转（保持原方向）", "No rotation")},
				{Value: "transpose=1", Label: st.T("顺时针旋转 90°", "Rotate 90° CW"), Desc: st.T("transpose=1 · 适合竖拍横放修正", "transpose=1 · Clockwise 90°")},
				{Value: "transpose=2", Label: st.T("逆时针旋转 90°", "Rotate 90° CCW"), Desc: st.T("transpose=2 · 向左旋转 90°", "transpose=2 · Counter-clockwise 90°")},
				{Value: "transpose=3", Label: st.T("顺时针 90° 并垂直翻转", "Rotate 90° CW + VFlip"), Desc: st.T("transpose=3 · 镜像翻转修正", "transpose=3 · Clockwise + vertical flip")},
			},
		},
	}
}

func aspectConvertGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("横屏转竖屏 (16:9 → 9:16)", "HORIZONTAL TO VERTICAL"),
			Options: []ComboOption{
				{Value: "H2V-T", Label: st.T("H2V-T · 模糊背景填充", "H2V-T · Blurred Background"), Desc: st.T("原画面居中保留，上下填充高斯模糊背景（短视频推荐）", "Centered video with blurred top/bottom fill")},
				{Value: "H2V-B", Label: st.T("H2V-B · 纯黑边填充", "H2V-B · Black Letterbox"), Desc: st.T("原画面居中完整保留，上下填充纯黑边", "Centered video with black bars")},
				{Value: "H2V-I", Label: st.T("H2V-I · 自定义背景图填充", "H2V-I · Custom Image BG"), Desc: st.T("需指定下方背景图，画面居中叠加在背景图上", "Overlay centered video on custom background image")},
			},
		},
		{
			Title: st.T("竖屏转横屏 (9:16 → 16:9)", "VERTICAL TO HORIZONTAL"),
			Options: []ComboOption{
				{Value: "V2H-T", Label: st.T("V2H-T · 模糊背景填充", "V2H-T · Blurred Background"), Desc: st.T("竖屏居中保留，左右填充高斯模糊背景（B站/YouTube 常用）", "Centered vertical video with blurred sides")},
				{Value: "V2H-B", Label: st.T("V2H-B · 纯黑边填充", "V2H-B · Black Pillarbox"), Desc: st.T("竖屏居中完整保留，左右填充纯黑边", "Centered vertical video with black sides")},
				{Value: "V2H-I", Label: st.T("V2H-I · 自定义背景图填充", "V2H-I · Custom Image BG"), Desc: st.T("需指定下方背景图，竖屏居中叠加在背景图上", "Overlay vertical video on custom background image")},
			},
		},
		{
			Title: st.T("关闭画幅转换", "DISABLE"),
			Options: []ComboOption{
				{Value: "", Label: st.T("不转换（保持源画幅）", "None (keep original aspect)")},
			},
		},
	}
}

func watermarkPosGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("水印停靠位置", "WATERMARK POSITION"),
			Options: []ComboOption{
				{Value: "bottom-right", Label: st.T("右下角 (推荐)", "Bottom Right"), Desc: st.T("最常用位置，对画面主体遮挡最少", "Default, least intrusive")},
				{Value: "top-right", Label: st.T("右上角", "Top Right"), Desc: st.T("适合台标 / Logo 展示", "Good for channel logo")},
				{Value: "bottom-left", Label: st.T("左下角", "Bottom Left"), Desc: st.T("注意避免与字幕区域重叠", "Watch out for subtitle area")},
				{Value: "top-left", Label: st.T("左上角", "Top Left"), Desc: st.T("适合时间码或左上角角标", "Good for corner badge")},
			},
		},
	}
}

func speedGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("慢放 (< 1.0)", "SLOW MOTION"),
			Options: []ComboOption{
				{Value: "0.5", Label: "0.5×", Desc: st.T("半速慢放（时长翻倍）", "Half speed")},
				{Value: "0.75", Label: "0.75×", Desc: st.T("轻度慢放（适合跟学/演示）", "Slightly slower")},
			},
		},
		{
			Title: st.T("加速 (> 1.0)", "FAST FORWARD"),
			Options: []ComboOption{
				{Value: "1.25", Label: "1.25×", Desc: st.T("轻快节奏（口播/网课推荐）", "Slightly faster")},
				{Value: "1.5", Label: "1.5×", Desc: st.T("高效加速（音画同步稳定）", "1.5x fast forward")},
				{Value: "2.0", Label: "2.0×", Desc: st.T("两倍速快进", "Double speed")},
			},
		},
		{
			Title: st.T("保持原速", "ORIGINAL"),
			Options: []ComboOption{
				{Value: "", Label: st.T("原速（不变速）", "Original speed")},
			},
		},
	}
}

func volumeGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("音量倍率调整", "VOLUME MULTIPLIER"),
			Options: []ComboOption{
				{Value: "0.5", Label: "0.5× (50%)", Desc: st.T("降低一半音量", "Half volume")},
				{Value: "0.8", Label: "0.8× (80%)", Desc: st.T("略微降低音量", "Slightly quieter")},
				{Value: "1.25", Label: "1.25× (125%)", Desc: st.T("轻度放大音量", "Slightly louder")},
				{Value: "1.5", Label: "1.5× (150%)", Desc: st.T("明显放大（人声偏小时常用）", "Noticeably louder")},
				{Value: "2.0", Label: "2.0× (200%)", Desc: st.T("两倍放大（注意避免爆音削波）", "Double volume (watch clipping)")},
			},
		},
		{
			Title: st.T("保持原音量", "ORIGINAL"),
			Options: []ComboOption{
				{Value: "", Label: st.T("不调整", "Keep original")},
			},
		},
	}
}

func loudnessGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("常用目标响度标准 (EBU R128)", "TARGET LOUDNESS STANDARDS"),
			Options: []ComboOption{
				{Value: "-14", Label: "-14 LUFS", Desc: st.T("YouTube / Spotify / B站 主流流媒体标准", "YouTube / Spotify / Web standard")},
				{Value: "-16", Label: "-16 LUFS", Desc: st.T("播客 / 移动端通用推荐（默认）", "Podcast / mobile recommended")},
				{Value: "-23", Label: "-23 LUFS", Desc: st.T("EBU R128 广播电视标准", "Broadcast EBU R128 standard")},
			},
		},
	}
}

func pixelFormatGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("标准 8-bit（高兼容）", "8-BIT STANDARD"),
			Options: []ComboOption{
				{Value: "yuv420p", Label: "yuv420p", Desc: st.T("所有播放器与手机均兼容（推荐）", "Universal playback compatibility")},
				{Value: "yuv422p", Label: "yuv422p", Desc: st.T("专业后期采样", "Broadcast / NLE chroma")},
				{Value: "yuv444p", Label: "yuv444p", Desc: st.T("无色度子采样，录屏文字更锐利", "Full chroma for screencasts")},
			},
		},
		{
			Title: st.T("10-bit 高动态范围", "10-BIT HDR / BANDING-FREE"),
			Options: []ComboOption{
				{Value: "yuv420p10le", Label: "yuv420p10le", Desc: st.T("减少暗部色带，适配 HEVC / AV1", "10-bit reduces color banding")},
			},
		},
	}
}

func resolutionGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("横屏常用 (16:9)", "LANDSCAPE 16:9"),
			Options: []ComboOption{
				{Value: "3840x2160", Label: "4K UHD (3840x2160)"},
				{Value: "2560x1440", Label: "2K QHD (2560x1440)"},
				{Value: "1920x1080", Label: "1080p Full HD (1920x1080)"},
				{Value: "1280x720", Label: "720p HD (1280x720)"},
				{Value: "854x480", Label: "480p SD (854x480)"},
			},
		},
		{
			Title: st.T("竖屏与方形（短视频）", "VERTICAL & SQUARE"),
			Options: []ComboOption{
				{Value: "1080x1920", Label: st.T("竖屏 1080p (1080x1920)", "Vertical 1080p (1080x1920)")},
				{Value: "720x1280", Label: st.T("竖屏 720p (720x1280)", "Vertical 720p (720x1280)")},
				{Value: "1080x1080", Label: st.T("方形 1:1 (1080x1080)", "Square 1:1 (1080x1080)")},
			},
		},
		{
			Title: st.T("保持原样", "ORIGINAL"),
			Options: []ComboOption{
				{Value: "", Label: st.T("保持源分辨率", "Keep original resolution")},
			},
		},
	}
}

func framerateGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("电影与标准视频", "CINEMA & STANDARD"),
			Options: []ComboOption{
				{Value: "24", Label: "24 fps", Desc: st.T("电影感帧率", "Cinema standard")},
				{Value: "25", Label: "25 fps", Desc: st.T("PAL 制式", "PAL standard")},
				{Value: "30", Label: "30 fps", Desc: st.T("通用流畅帧率", "Standard web video")},
			},
		},
		{
			Title: st.T("高帧率与动图", "HIGH FPS & GIF"),
			Options: []ComboOption{
				{Value: "60", Label: "60 fps", Desc: st.T("游戏/高刷录屏", "Smooth motion / gaming")},
				{Value: "15", Label: "15 fps", Desc: st.T("轻量化 GIF / 低体积录屏", "Compact GIF / slides")},
			},
		},
	}
}

func videoBitrateGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("网络与社交压缩", "WEB & SOCIAL"),
			Options: []ComboOption{
				{Value: "1500k", Label: "1.5 Mbps (1500k)", Desc: st.T("720p 轻量化", "Compact 720p")},
				{Value: "3M", Label: "3 Mbps (3M)", Desc: st.T("1080p 日常分享", "Web 1080p")},
				{Value: "5M", Label: "5 Mbps (5M)", Desc: st.T("1080p 清晰画质", "Crisp 1080p")},
			},
		},
		{
			Title: st.T("高码率与 4K", "HIGH BITRATE & 4K"),
			Options: []ComboOption{
				{Value: "8M", Label: "8 Mbps (8M)", Desc: st.T("1080p60 / 高动态画面", "1080p60 / high motion")},
				{Value: "15M", Label: "15 Mbps (15M)", Desc: st.T("2K / 4K 均衡", "2K / 4K balanced")},
				{Value: "25M", Label: "25 Mbps (25M)", Desc: st.T("4K 高画质母带", "4K high quality")},
			},
		},
	}
}

func audioBitrateGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("语音与播客", "VOICE & COMPACT"),
			Options: []ComboOption{
				{Value: "96k", Label: "96 kbps", Desc: st.T("纯人声/小体积", "Speech / compact")},
				{Value: "128k", Label: "128 kbps", Desc: st.T("社交视频常用", "Standard web audio")},
			},
		},
		{
			Title: st.T("音乐与高音质", "MUSIC & HIGH QUALITY"),
			Options: []ComboOption{
				{Value: "192k", Label: "192 kbps", Desc: st.T("日常推荐均衡档", "Recommended default")},
				{Value: "256k", Label: "256 kbps", Desc: st.T("高质量 AAC/Opus", "High quality")},
				{Value: "320k", Label: "320 kbps", Desc: st.T("MP3/AAC 最高常用档", "Max standard bitrate")},
			},
		},
	}
}

// recommendedQualityForCodec returns default quality_mode & quality_value from the central ffmpeg spec.
func recommendedQualityForCodec(codec string) (mode, val string) {
	if spec, ok := ffmpeg.GetVideoCodecSpec(codec); ok {
		return spec.DefaultQualityMode, spec.DefaultQualityValue
	}
	return "", ""
}

// crfGuideText returns a concise, codec-aware contextual guide aligned with docs/references/encoding-recommendations.md.
func crfGuideText(st *AppState, codec, mode string) string {
	c := strings.ToLower(strings.TrimSpace(codec))
	if c == "copy" || c == "none" {
		return ""
	}
	if mode == "q" || strings.Contains(c, "videotoolbox") {
		return st.T(
			"画质参考：VideoToolbox -q:v 范围 1–100，数值越大画质越高（日常推荐 60–75，默认 65）。",
			"Quality guide: VideoToolbox -q:v ranges 1–100; higher = better quality (60–75 recommended, default 65).",
		)
	}
	switch c {
	case "libx265":
		return st.T(
			"画质参考：数值越小画质越高；x265 综合推荐 CRF 23–25（默认 24，16–20 近肉眼无损）。已被强压过的视频难以二次压小。",
			"Quality guide: Lower = higher quality; x265 sweet spot is CRF 23–25 (default 24, 16–20 near lossless).",
		)
	case "libsvtav1":
		return st.T(
			"画质参考：数值越小画质越高；SVT-AV1 综合推荐 CRF 32–34（默认 32），搭配 preset 6 兼顾速度与压缩率。",
			"Quality guide: Lower = higher quality; SVT-AV1 sweet spot is CRF 32–34 (default 32) with preset 6.",
		)
	case "av1_nvenc":
		return st.T(
			"画质参考：NVENC AV1 推荐 CQ 36（万能高性价比甜点，不适合原本模糊片源）；显卡算力充裕建议选 p6/p7。",
			"Quality guide: NVENC AV1 sweet spot is CQ 36 (avoid on already blurry sources); use preset p6/p7.",
		)
	case "hevc_nvenc", "h264_nvenc":
		return st.T(
			"画质参考：NVENC 推荐 CQ 26–28（默认 28），硬编压缩率略弱于软编，建议搭配 p6/p7 速度档位。",
			"Quality guide: NVENC sweet spot is CQ 26–28 (default 28); pair with preset p6/p7.",
		)
	case "libvpx-vp9":
		return st.T(
			"画质参考：VP9 推荐 CRF 31（自动附带 -b:v 0 启用恒定质量模式），适合 .webm 网页发布。",
			"Quality guide: VP9 sweet spot is CRF 31 (auto-adds -b:v 0 for constant quality).",
		)
	case "h264_qsv", "hevc_qsv", "av1_qsv":
		return st.T(
			"画质参考：Intel QSV 推荐 QP 28–32（H.264 28 / H.265 30 / AV1 32），数值越小画质越高。",
			"Quality guide: Intel QSV recommended QP is 28–32 (lower = higher quality).",
		)
	case "h264_amf", "hevc_amf":
		return st.T(
			"画质参考：AMD AMF 推荐 QP 32–34（HEVC 32 / H.264 34），日常归档更推荐使用 CPU 软编。",
			"Quality guide: AMD AMF recommended QP is 32–34; CPU encoders are preferred for archival.",
		)
	default:
		return st.T(
			"画质参考：数值越小画质越高；H.264 推荐 23（16 近无损），H.265 推荐 24，SVT-AV1 推荐 32，NVENC AV1 推荐 36。",
			"Quality guide: Lower = higher quality; H.264: 23, H.265: 24, SVT-AV1: 32, NVENC AV1: 36.",
		)
	}
}
