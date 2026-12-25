package uiapp

import (
	"runtime"
	"strings"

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
			{Value: "h264_videotoolbox", Label: "H.264 (Apple VideoToolbox)", Desc: st.T("macOS 硬件加速，极速压制", "macOS HW accelerated")},
			{Value: "hevc_videotoolbox", Label: "H.265 / HEVC (VideoToolbox)", Desc: st.T("macOS 硬件加速，体积更小", "macOS HW HEVC")},
		}
	} else {
		hw = []ComboOption{
			{Value: "h264_nvenc", Label: "H.264 (NVIDIA NVENC)", Desc: st.T("N卡硬件加速", "NVIDIA HW H.264")},
			{Value: "hevc_nvenc", Label: "H.265 (NVIDIA NVENC)", Desc: st.T("N卡硬件加速，高压缩", "NVIDIA HW HEVC")},
			{Value: "av1_nvenc", Label: "AV1 (NVIDIA NVENC)", Desc: st.T("RTX 40系硬件 AV1", "RTX 40-series AV1")},
			{Value: "h264_qsv", Label: "H.264 (Intel QSV)", Desc: st.T("核显/独显硬件加速", "Intel QuickSync")},
			{Value: "hevc_qsv", Label: "H.265 (Intel QSV)", Desc: st.T("Intel 硬件 HEVC", "Intel QSV HEVC")},
			{Value: "h264_amf", Label: "H.264 (AMD AMF)", Desc: st.T("A卡硬件加速", "AMD HW H.264")},
			{Value: "hevc_amf", Label: "H.265 (AMD AMF)", Desc: st.T("A卡硬件 HEVC", "AMD HW HEVC")},
		}
	}

	return []ComboGroup{
		{
			Title:   st.T("硬件加速（当前平台）", "HARDWARE ACCELERATED"),
			Options: hw,
		},
		{
			Title: st.T("软件编码（高画质推荐）", "SOFTWARE ENCODERS"),
			Options: []ComboOption{
				{Value: "libx264", Label: "H.264 / AVC (x264)", Desc: st.T("通用兼容性最佳，推荐 CRF 20-23", "Best compatibility, CRF 20-23")},
				{Value: "libx265", Label: "H.265 / HEVC (x265)", Desc: st.T("高压缩率，推荐 CRF 22-26", "High efficiency, CRF 22-26")},
				{Value: "libsvtav1", Label: "AV1 (SVT-AV1)", Desc: st.T("新一代开源编码，推荐 CRF 25-35", "Next-gen open codec, CRF 25-35")},
				{Value: "libvpx-vp9", Label: "VP9 (WebM)", Desc: st.T("适合网页流媒体发布", "Web-friendly streaming")},
			},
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
				{Value: "aac", Label: "AAC", Desc: st.T("MP4/MOV 最佳兼容，推荐 128k-192k", "Standard for MP4/MOV")},
				{Value: "libopus", Label: "Opus (libopus)", Desc: st.T("低码率高音质，适合 WebM/MKV", "Best quality per bit")},
				{Value: "libmp3lame", Label: "MP3 (LAME)", Desc: st.T("老旧设备通用音频格式", "Universal legacy audio")},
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

func qualityModeGroups(st *AppState) []ComboGroup {
	return []ComboGroup{
		{
			Title: st.T("恒定质量模式", "CONSTANT QUALITY"),
			Options: []ComboOption{
				{Value: "crf", Label: "CRF (-crf)", Desc: st.T("x264 / x265 / SVT-AV1 推荐", "Best for x264/x265/AV1")},
				{Value: "cq", Label: "CQ (-cq)", Desc: st.T("NVIDIA NVENC 硬件恒定质量", "NVIDIA NVENC quality")},
				{Value: "qp", Label: "QP (-qp)", Desc: st.T("固定量化参数", "Constant quantizer")},
				{Value: "q", Label: "Q (-q:v)", Desc: st.T("VideoToolbox (1-100, 越大越好) / MJPEG", "VideoToolbox / VBR quality")},
			},
		},
		{
			Title: st.T("关闭恒定质量", "DISABLE"),
			Options: []ComboOption{
				{Value: "", Label: st.T("不使用（改用目标码率）", "None (use bitrate)")},
			},
		},
	}
}

func speedPresetGroups(st *AppState) []ComboGroup {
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

// recommendedQualityForCodec returns sensible default quality_mode & quality_value for an encoder.
func recommendedQualityForCodec(codec string) (mode, val string) {
	switch strings.ToLower(strings.TrimSpace(codec)) {
	case "libx264":
		return "crf", "23"
	case "libx265":
		return "crf", "26"
	case "libsvtav1":
		return "crf", "30"
	case "libvpx-vp9":
		return "crf", "30"
	case "h264_nvenc", "hevc_nvenc", "av1_nvenc":
		return "cq", "24"
	case "h264_videotoolbox", "hevc_videotoolbox":
		return "q", "65"
	case "h264_qsv", "hevc_qsv", "h264_amf", "hevc_amf":
		return "qp", "24"
	default:
		return "", ""
	}
}

// crfGuideText returns a concise, codec-aware contextual guide for quality values.
func crfGuideText(st *AppState, codec, mode string) string {
	c := strings.ToLower(strings.TrimSpace(codec))
	if c == "copy" || c == "none" {
		return ""
	}
	if mode == "q" || strings.Contains(c, "videotoolbox") {
		return st.T(
			"画质参考：VideoToolbox -q:v 范围 1–100，数值越大画质越高（日常推荐 60–75）。",
			"Quality guide: VideoToolbox -q:v ranges 1–100; higher = better quality (60–75 recommended).",
		)
	}
	switch c {
	case "libx265":
		return st.T(
			"画质参考：数值越小画质越高、体积越大；H.265 (x265) 推荐 22–26（20 近无损，28 偏压缩）。",
			"Quality guide: Lower = higher quality & larger file; x265 sweet spot is 22–26.",
		)
	case "libsvtav1":
		return st.T(
			"画质参考：数值越小画质越高；SVT-AV1 推荐 25–35（30 为体积与画质甜点）。",
			"Quality guide: Lower = higher quality; SVT-AV1 sweet spot is 25–35 (30 balanced).",
		)
	case "h264_nvenc", "hevc_nvenc", "av1_nvenc":
		return st.T(
			"画质参考：NVENC CQ 数值越小画质越高，推荐 20–26（24 兼顾速度与体积）。",
			"Quality guide: NVENC CQ lower = higher quality; 20–26 recommended.",
		)
	default:
		return st.T(
			"画质参考：数值越小画质越高、体积越大；H.264 推荐 20–23，H.265 推荐 22–26，AV1 推荐 25–35。",
			"Quality guide: Lower = higher quality & larger file; H.264: 20–23, H.265: 22–26, AV1: 25–35.",
		)
	}
}
