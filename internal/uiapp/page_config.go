package uiapp

import (
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/preset"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderConfigPage(st *AppState) {
	presets, _ := preset.List()
	presetIDs := make([]string, 0, len(presets))
	presetNames := make(map[string]string, len(presets))
	for _, p := range presets {
		presetIDs = append(presetIDs, p.ID)
		presetNames[p.ID] = p.Name
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(
			st.T("命令配置", "Command Config"),
			st.T("配置视频/音频编码、滤镜与横竖屏画幅、时间裁剪，实时预览并校验 FFmpeg 命令。", "Configure codecs, filters, aspect conversion, and clipping with live command validation."),
		)

		// Sub-tab bar + Preset selector
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Dynamic(func() {
				cur := st.ConfigTab.Get()
				tabs := []struct {
					id    string
					label string
				}{
					{"transcode", st.T("转码参数", "Transcode")},
					{"filters", st.T("滤镜与画幅", "Filters")},
					{"clip", st.T("视频裁剪", "Clip")},
				}
				ui.Row().Style(s.Gap(6)).Children(func() {
					for _, tb := range tabs {
						t := tb
						bg := colNeutralBg
						fg := colNeutralText
						if cur == t.id {
							bg = s.Palette.Selection
							fg = s.Palette.Accent
						}
						ui.ButtonBase().Style(
							s.PaddingX(14),
							s.PaddingY(7),
							s.Radius(8),
							s.Cursor(s.CursorPointer),
							s.Background(bg),
						).OnClick(func() {
							st.ConfigTab.Set(t.id)
						}).Children(func() {
							ui.Text(t.label).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(fg))
						})
					}
				})
			})

			ui.Spacer()
			ui.SelectNamed(st.SelectedPreset, presetIDs, func(id string) string {
				if name, ok := presetNames[id]; ok {
					return name
				}
				return id
			})
			ui.Button(st.T("加载预设", "Load Preset")).OnClick(func() {
				st.ApplyPreset(st.SelectedPreset.Get())
			})
		})

		// Active sub-tab form
		ui.DynamicOn(func() string { return st.ConfigTab.Get() }, func(tab string) {
			switch tab {
			case "filters":
				renderFiltersTab(st)
			case "clip":
				renderClipTab(st)
			default:
				renderTranscodeTab(st)
			}
		})

		// Live FFmpeg Command Preview + Copy + Validation
		ui.Dynamic(func() {
			cfg := st.CurrentConfig()
			val := ffmpeg.ValidateConfigDetailed(cfg, ffmpeg.ValidationContext{PreviewMode: true})
			ffBin, _ := ffmpeg.ResolveBinary("ffmpeg", st.FFmpegPath.Get())
			res, err := ffmpeg.BuildCommandWithDuration(ffBin, "input.mp4", "", cfg, 0, true)

			errMsg := ""
			cmdText := ""
			if err != nil {
				errMsg = err.Error()
			} else {
				cmdText = res.Command
			}
			var warnMsgs []string
			for _, w := range val.Warnings {
				warnMsgs = append(warnMsgs, w.Message)
			}
			commandPreviewCard(
				st,
				st.T("实时 FFmpeg 命令预览与规则校验", "Live FFmpeg Command Preview & Validation"),
				cmdText,
				errMsg,
				strings.Join(warnMsgs, " | "),
			)
		})
	})
}

func renderTranscodeTab(st *AppState) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(st.T("编码与质量参数", "Encoding & Quality")).Style(s.FontSize(15), s.FontWeight(s.Semibold))

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			fieldCol(st.T("视频编码器", "Video Codec"), func() {
				ui.Select(st.VideoCodec, []string{
					"libx264", "libx265", "libsvtav1", "libvpx-vp9",
					"h264_videotoolbox", "hevc_videotoolbox",
					"h264_nvenc", "hevc_nvenc", "av1_nvenc",
					"h264_amf", "hevc_amf", "h264_qsv", "hevc_qsv",
					"copy", "none",
				})
			})
			fieldCol(st.T("音频编码器", "Audio Codec"), func() {
				ui.Select(st.AudioCodec, []string{"aac", "opus", "flac", "libmp3lame", "alac", "copy", "none"})
			})
			fieldCol(st.T("封装格式", "Output Ext"), func() {
				ui.Select(st.OutputExtension, []string{".mp4", ".mkv", ".mov", ".avi", ".mp3", ".m4a", ".flac", ".wav"})
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			fieldCol(st.T("质量模式", "Quality Mode"), func() {
				ui.Select(st.QualityMode, []string{"", "crf", "cq", "qp", "q"})
			})
			fieldCol(st.T("质量值 (CRF/CQ)", "Quality Value"), func() {
				ui.TextInput(st.QualityValue)
			})
			fieldCol(st.T("编码速度预设", "Speed Preset"), func() {
				ui.Select(st.SpeedPreset, []string{"", "ultrafast", "superfast", "veryfast", "faster", "fast", "medium", "slow", "slower", "veryslow"})
			})
			fieldCol(st.T("像素格式", "Pixel Format"), func() {
				ui.Select(st.PixelFormat, []string{"", "yuv420p", "yuv420p10le", "yuv422p", "yuv444p"})
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			fieldCol(st.T("分辨率 (WxH)", "Resolution"), func() {
				ui.TextInput(st.Resolution)
			})
			fieldCol(st.T("帧率 (FPS)", "Framerate"), func() {
				ui.TextInput(st.Framerate)
			})
			fieldCol(st.T("视频码率 (如 5M)", "Video Bitrate"), func() {
				ui.TextInput(st.VideoBitrate)
			})
			fieldCol(st.T("音频码率 (如 192k)", "Audio Bitrate"), func() {
				ui.TextInput(st.AudioBitrate)
			})
		})
	})
}

func renderFiltersTab(st *AppState) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(st.T("画面滤镜、横竖屏转换与音频处理", "Video Filters, Aspect Convert & Audio")).Style(s.FontSize(15), s.FontWeight(s.Semibold))

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			fieldCol(st.T("旋转 (与横竖屏互斥)", "Rotate"), func() {
				ui.Select(st.Rotate, []string{"", "transpose=1", "transpose=2", "transpose=3"})
			})
			fieldCol(st.T("横竖屏转换 (6模式)", "Aspect Convert"), func() {
				ui.Select(st.AspectConvert, []string{"", "H2V-I", "H2V-T", "H2V-B", "V2H-I", "V2H-T", "V2H-B"})
			})
			fieldCol(st.T("目标画幅 (如 1080x1920)", "Target Resolution"), func() {
				ui.TextInput(st.TargetResolution)
			})
			fieldCol(st.T("裁剪 (W:H:X:Y)", "Crop"), func() {
				ui.TextInput(st.Crop)
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			fieldCol(st.T("背景图 (H2V-I / V2H-I)", "Background Image"), func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.TextInput(st.BgImagePath).Style(s.Grow(1))
					ui.Button(st.T("浏览", "Browse")).OnClick(func() {
						st.PickFile(st.T("选择背景图片", "Select Background Image"), func(path string) {
							st.BgImagePath.Set(path)
						})
					})
				})
			})
			fieldCol(st.T("水印图片", "Watermark Image"), func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.TextInput(st.WatermarkPath).Style(s.Grow(1))
					ui.Button(st.T("浏览", "Browse")).OnClick(func() {
						st.PickFile(st.T("选择水印图片", "Select Watermark Image"), func(path string) {
							st.WatermarkPath.Set(path)
						})
					})
				})
			})
			fieldCol(st.T("水印位置", "Watermark Pos"), func() {
				ui.Select(st.WatermarkPosition, []string{"top-left", "top-right", "bottom-left", "bottom-right"})
			})
			fieldCol(st.T("水印边距 (px)", "Margin"), func() {
				ui.TextInput(st.WatermarkMargin)
			})
		})

		ui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			fieldCol(st.T("倍速 (0.25–4.0)", "Speed"), func() {
				ui.TextInput(st.Speed)
			})
			fieldCol(st.T("音量倍率 (如 1.5)", "Volume"), func() {
				ui.TextInput(st.Volume)
			})
			fieldCol(st.T("响度归一化 (EBU R128)", "Loudnorm"), func() {
				ui.Switch(st.AudioNormalize, st.T("启用 loudnorm", "Enable loudnorm"))
			})
			fieldCol(st.T("目标响度 (LUFS)", "Target LUFS"), func() {
				ui.TextInput(st.TargetLoudness)
			})
		})
	})
}

func renderClipTab(st *AppState) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(st.T("视频裁剪（精确截取 / 去片头片尾）", "Video Clipping")).Style(s.FontSize(15), s.FontWeight(s.Semibold))
		ui.Switch(st.ClipEnabled, st.T("启用视频裁剪", "Enable Clipping"))

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			fieldCol(st.T("裁剪模式", "Clip Mode"), func() {
				ui.Select(st.ClipMode, []string{"cut", "extract"})
			})
			fieldCol(st.T("起始时间 (H:mm:ss.fff)", "Start Time"), func() {
				ui.TextInput(st.ClipStart)
			})
			fieldCol(st.T("结束时间 / 去片尾时长", "End Time / Tail"), func() {
				ui.TextInput(st.ClipEnd)
			})
			fieldCol(st.T("无损拷贝", "Lossless"), func() {
				ui.Switch(st.ClipUseCopy, st.T("使用 -c copy", "Use -c copy"))
			})
		})
	})
}

func fieldCol(label string, control func()) {
	ui.Column().Style(s.Grow(1), s.Gap(5)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
		control()
	})
}
