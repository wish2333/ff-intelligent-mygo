package uiapp

import (
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/preset"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func presetComboGroups(st *AppState, items []model.Preset) []ComboGroup {
	var builtins, custom []ComboOption
	for _, p := range items {
		opt := ComboOption{Value: p.ID, Label: p.Name, Desc: p.Description}
		if p.IsDefault {
			builtins = append(builtins, opt)
		} else {
			custom = append(custom, opt)
		}
	}
	var groups []ComboGroup
	if len(builtins) > 0 {
		groups = append(groups, ComboGroup{Title: st.T("内置场景预设", "BUILT-IN PRESETS"), Options: builtins})
	}
	if len(custom) > 0 {
		groups = append(groups, ComboGroup{Title: st.T("自定义预设", "CUSTOM PRESETS"), Options: custom})
	}
	return groups
}

func renderConfigPage(st *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(
			st.T("命令配置", "Command Config"),
			st.T("所有参数均支持自由输入与分组联想筛选；内置硬件编码感知、预设管理与实时命令校验。", "All parameters support free-text entry and grouped autocomplete with HW awareness, presets, and live validation."),
		)

		// Sub-tab bar + Grouped Preset Manager
		ui.Column().Style(cardStyle()).Children(func() {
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
						{"tools", st.T("目标体积与试压", "Size & Preview")},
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

				ui.Dynamic(func() {
					_ = st.PresetRevision.Get()
					presets, _ := preset.List()
					selID := st.SelectedPreset.Get()
					var activePreset *model.Preset
					for i := range presets {
						if presets[i].ID == selID {
							activePreset = &presets[i]
							break
						}
					}

					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Box().Style(s.Width(250)).Children(func() {
							GroupedCombo(st.SelectedPreset, presetComboGroups(st, presets), GroupedComboOptions{
								Placeholder: st.T("选择或搜索预设…", "Select or search preset..."),
								OnSelect: func(id string) {
									st.ApplyPreset(id)
								},
								EmptyHint: st.T("未匹配到预设名称", "No matching preset"),
							})
						})
						ui.Button(st.T("保存当前为预设", "Save Preset")).OnClick(func() {
							st.ShowSavePreset.Update(func(v bool) bool { return !v })
						})
						if activePreset != nil && !activePreset.IsDefault {
							if st.ConfirmDeletePreset.Get() {
								ui.Button(st.T("确认删除", "Confirm Delete")).OnClick(func() {
									st.DeleteSelectedPreset()
								})
								ui.Button(st.T("取消", "Cancel")).OnClick(func() {
									st.ConfirmDeletePreset.Set(false)
								})
							} else {
								ui.Button(st.T("删除预设", "Delete")).OnClick(func() {
									st.ConfirmDeletePreset.Set(true)
								})
							}
						}
					})
				})
			})

			// Active preset description + Inline Save Preset drawer
			ui.Dynamic(func() {
				_ = st.PresetRevision.Get()
				selID := st.SelectedPreset.Get()
				if p, err := preset.Get(selID); err == nil && p.Description != "" {
					ui.Text(st.T("当前预设说明：", "Preset note: ") + p.Name + " — " + p.Description).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				}
				if st.ShowSavePreset.Get() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Align(s.Center),
						s.Gap(8),
						s.Padding(10),
						s.Radius(8),
						s.Background(colNeutralBg),
					).Children(func() {
						ui.TextInput(st.NewPresetName).Placeholder(st.T("新预设名称（如：B站 1080p60）", "Preset name...")).Style(s.Width(220))
						ui.TextInput(st.NewPresetDesc).Placeholder(st.T("简短说明（可选）", "Short description (optional)")).Style(s.Grow(1))
						ui.PrimaryButton(st.T("确认保存", "Save")).OnClick(func() {
							st.SaveCurrentPreset()
						})
						ui.Button(st.T("取消", "Cancel")).OnClick(func() {
							st.ShowSavePreset.Set(false)
						})
					})
				}
			})
		})

		// Active sub-tab form
		ui.DynamicOn(func() string { return st.ConfigTab.Get() }, func(tab string) {
			switch tab {
			case "filters":
				renderFiltersTab(st)
			case "clip":
				renderClipTab(st)
			case "tools":
				renderToolsTab(st)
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
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(st.T("编码与质量参数", "Encoding & Quality")).Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Text(st.T("支持点击下拉分组或直接输入自定义 FFmpeg 参数", "Pick from grouped options or type custom values")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})

			// Row 1: Video Codec, Audio Codec, Output Container
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("视频编码器", "Video Codec"), func() {
					GroupedCombo(st.VideoCodec, videoCodecGroups(st), GroupedComboOptions{
						Placeholder: "libx264 / copy / none",
						OnSelect: func(val string) {
							st.OnVideoCodecChange(val)
						},
						EmptyHint: st.T("将使用自定义视频编码器参数", "Will use custom video codec"),
					})
				})
				fieldCol(st.T("音频编码器", "Audio Codec"), func() {
					GroupedCombo(st.AudioCodec, audioCodecGroups(st), GroupedComboOptions{
						Placeholder: "aac / copy / none",
						OnSelect: func(val string) {
							st.OnAudioCodecChange(val)
						},
						EmptyHint: st.T("将使用自定义音频编码器参数", "Will use custom audio codec"),
					})
				})
				fieldCol(st.T("封装格式", "Output Ext"), func() {
					GroupedCombo(st.OutputExtension, outputExtGroups(st), GroupedComboOptions{
						Placeholder: ".mp4 / .mkv / .mov",
						EmptyHint:   st.T("将使用自定义封装扩展名", "Will use custom container extension"),
					})
				})
			})

			// Reactive dependent fields (disabled when video/audio codec is copy or none)
			ui.Dynamic(func() {
				vc := strings.ToLower(strings.TrimSpace(st.VideoCodec.Get()))
				ac := strings.ToLower(strings.TrimSpace(st.AudioCodec.Get()))
				qm := strings.TrimSpace(st.QualityMode.Get())
				videoDisabled := vc == "copy" || vc == "none"
				audioDisabled := ac == "copy" || ac == "none"

				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					// Smart Remux tip banner when re-encoding with no filter/resolution/clip edits
					if !videoDisabled &&
						strings.TrimSpace(st.Resolution.Get()) == "" &&
						strings.TrimSpace(st.Rotate.Get()) == "" &&
						strings.TrimSpace(st.AspectConvert.Get()) == "" &&
						strings.TrimSpace(st.Crop.Get()) == "" &&
						!st.ClipEnabled.Get() {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Align(s.Center),
							s.Gap(8),
							s.PaddingX(10),
							s.PaddingY(7),
							s.Radius(8),
							s.Background(colInfoBg),
						).Children(func() {
							ui.Text(st.T("仅需更换文件封装格式（如 MKV → MP4）？可跳过耗时重编码，秒级无损完成。", "Only changing container format? Skip slow re-encoding with lossless stream copy.")).Style(s.Grow(1), s.FontSize(11), s.TextColor(colInfoText))
							ui.Button(st.T("一键无损换封装", "Quick Remux")).OnClick(func() {
								st.EnableQuickRemux()
							})
						})
					}

					// Row 2: Quality Mode, Quality Value, Speed Preset, Pixel Format
					ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						fieldCol(st.T("质量模式", "Quality Mode"), func() {
							GroupedCombo(st.QualityMode, qualityModeGroups(st), GroupedComboOptions{
								Placeholder: "crf / cq / qp / q",
								Disabled:    videoDisabled,
							})
						})
						fieldCol(st.T("质量值 (CRF/CQ)", "Quality Value"), func() {
							in := ui.TextInput(st.QualityValue).Placeholder("23")
							if videoDisabled {
								in.Disabled(true)
							}
						})
						fieldCol(st.T("编码速度预设", "Speed Preset"), func() {
							GroupedCombo(st.SpeedPreset, speedPresetGroups(st), GroupedComboOptions{
								Placeholder: "medium / slow / p4",
								Disabled:    videoDisabled,
								EmptyHint:   st.T("将使用自定义预设档位", "Will use custom speed preset"),
							})
						})
						fieldCol(st.T("像素格式", "Pixel Format"), func() {
							GroupedCombo(st.PixelFormat, pixelFormatGroups(st), GroupedComboOptions{
								Placeholder: "yuv420p",
								Disabled:    videoDisabled,
								EmptyHint:   st.T("将使用自定义像素格式", "Will use custom pixel format"),
							})
						})
					})

					// Contextual CRF/CQ guide
					if guide := crfGuideText(st, vc, qm); guide != "" {
						ui.Text(guide).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					}

					// Row 3: Resolution, Framerate, Video Bitrate, Audio Bitrate
					ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						fieldCol(st.T("分辨率 (WxH)", "Resolution"), func() {
							GroupedCombo(st.Resolution, resolutionGroups(st), GroupedComboOptions{
								Placeholder: st.T("保持原样或输入如 1920x1080", "Keep original or WxH"),
								Disabled:    videoDisabled,
								EmptyHint:   st.T("将按输入的自定义 WxH 分辨率缩放", "Will scale to custom WxH"),
							})
						})
						fieldCol(st.T("帧率 (FPS)", "Framerate"), func() {
							GroupedCombo(st.Framerate, framerateGroups(st), GroupedComboOptions{
								Placeholder: st.T("保持原样或输入如 30", "Keep original or FPS"),
								Disabled:    videoDisabled,
								EmptyHint:   st.T("将使用自定义帧率", "Will use custom framerate"),
							})
						})
						fieldCol(st.T("视频码率", "Video Bitrate"), func() {
							GroupedCombo(st.VideoBitrate, videoBitrateGroups(st), GroupedComboOptions{
								Placeholder: st.T("留空走 CRF，或如 5M", "Empty for CRF, or 5M"),
								Disabled:    videoDisabled,
								EmptyHint:   st.T("将使用自定义视频码率", "Will use custom video bitrate"),
							})
						})
						fieldCol(st.T("音频码率", "Audio Bitrate"), func() {
							GroupedCombo(st.AudioBitrate, audioBitrateGroups(st), GroupedComboOptions{
								Placeholder: "192k",
								Disabled:    audioDisabled,
								EmptyHint:   st.T("将使用自定义音频码率", "Will use custom audio bitrate"),
							})
						})
					})

					// Row 4: VBV MaxBitrate / Bufsize + Strip Metadata + No Upscale
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						fieldCol(st.T("峰值码率 (-maxrate)", "Max Bitrate"), func() {
							in := ui.TextInput(st.MaxBitrate).Placeholder(st.T("可选，如 8M", "Optional, e.g. 8M"))
							if videoDisabled {
								in.Disabled(true)
							}
						})
						fieldCol(st.T("缓冲区 (-bufsize)", "Bufsize"), func() {
							in := ui.TextInput(st.Bufsize).Placeholder(st.T("可选，如 16M", "Optional, e.g. 16M"))
							if videoDisabled {
								in.Disabled(true)
							}
						})
						fieldCol(st.T("隐私元数据", "Metadata"), func() {
							ui.Switch(st.StripMetadata, st.T("清除元数据 (-map_metadata -1)", "Strip metadata"))
						})
						fieldCol(st.T("分辨率保护", "Upscale Guard"), func() {
							ui.Switch(st.NoUpscale, st.T("不放大低分辨率源", "Do not upscale"))
						})
					})
				})
			})
		})

	})
}

func renderToolsTab(st *AppState) {
	ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(st.T("效率工具：目标体积反算码率 & 15 秒短片试压", "Utilities: Target Size Calculator & 15s Preview Clip")).Style(s.FontSize(14), s.FontWeight(s.Semibold))

			ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(10)).Children(func() {
				fieldCol(st.T("目标体积 (MB)", "Target Size (MB)"), func() {
					ui.TextInput(st.TargetSizeMB).Placeholder("25")
				})
				fieldCol(st.T("视频时长 (秒，留空自动取队列首文件)", "Duration (sec, auto from queue)"), func() {
					ui.TextInput(st.CalcDurationSec).Placeholder(st.T("例如 120", "e.g. 120"))
				})
				ui.Button(st.T("计算推荐码率", "Calculate")).OnClick(func() {
					st.CalculateTargetBitrate()
				})
				ui.PrimaryButton(st.T("应用到视频码率", "Apply Bitrate")).OnClick(func() {
					st.ApplyCalculatedBitrate()
				})
			})

			ui.Dynamic(func() {
				res := st.CalcResultText.Get()
				if res != "" {
					ui.Text(res).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(colInfoText))
				}
			})

			ui.Divider()

			ui.Dynamic(func() {
				running := st.PreviewRunning.Get()
				lastPath := st.PreviewLastPath.Get()
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(st.T("短片试压：按当前参数截取前 15 秒快速验证画质与体积。", "Preview Clip: encode the first 15s with current settings to verify quality before full batch.")).Style(s.Grow(1), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					if running {
						ui.Button(st.T("试压进行中…", "Encoding preview...")).Disabled(true)
					} else {
						ui.Button(st.T("选文件试压 15s", "Pick & Preview 15s")).OnClick(func() {
							st.PickFile(st.T("选择用于 15 秒试压的媒体文件", "Select media file for 15s preview"), func(path string) {
								st.RunPreviewClip(path)
							})
						})
						ui.PrimaryButton(st.T("用队列首文件试压 15s", "Preview Queue #1 (15s)")).OnClick(func() {
							st.RunPreviewClip("")
						})
					}
					if lastPath != "" {
						ui.Button(st.T("打开上次样片", "Open Last")).OnClick(func() {
							st.OpenOutputFile(lastPath)
						})
					}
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
				GroupedCombo(st.TargetResolution, resolutionGroups(st), GroupedComboOptions{
					Placeholder: "1080x1920",
				})
			})
			fieldCol(st.T("裁剪 (W:H:X:Y)", "Crop"), func() {
				ui.TextInput(st.Crop).Placeholder("1920:1080:0:0")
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
				ui.TextInput(st.Speed).Placeholder("1.0")
			})
			fieldCol(st.T("音量倍率 (如 1.5)", "Volume"), func() {
				ui.TextInput(st.Volume).Placeholder("1.0")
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
				ui.TextInput(st.ClipStart).Placeholder("0:00:05.000")
			})
			fieldCol(st.T("结束时间 / 去片尾时长", "End Time / Tail"), func() {
				ui.TextInput(st.ClipEnd).Placeholder("0:01:30.000")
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
