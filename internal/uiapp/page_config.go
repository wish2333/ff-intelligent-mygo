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
	leftPane := func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						pageHeader(
							st.T("命令配置", "Command Config"),
							st.T("所有参数均支持自由输入与分组联想筛选；内置硬件编码感知、参数冲突防护与右侧固定命令校验。", "All parameters support free-text entry and grouped autocomplete with a pinned live command preview."),
						)
					})
					ui.Dynamic(func() {
						hidden := st.ConfigPreviewHidden.Get()
						label := st.T("收起命令预览", "Hide Preview")
						if hidden {
							label = st.T("展开命令预览", "Show Preview")
						}
						ui.Button(label).OnClick(func() {
							st.ConfigPreviewHidden.Set(!hidden)
						})
					})
				})

				// Per-task independent config editing banner (Base + Patch mode)
				ui.Dynamic(func() {
					tid := st.EditingConfigTaskID.Get()
					if tid == "" {
						return
					}
					task, ok := st.Queue.Get(tid)
					if !ok {
						return
					}
					ui.Row().Style(
						s.Width(s.Fill),
						s.PaddingX(14),
						s.PaddingY(10),
						s.Align(s.Center),
						s.Gap(8),
						s.Wrap(true),
						s.Radius(10),
						s.BorderWidth(1),
						s.BorderStyle(s.Solid),
						s.BorderColor(s.Palette.Accent),
						s.Background(s.Palette.Selection),
					).Children(func() {
						ui.Text(st.T("正在编辑独立配置：", "Editing Independent Config: ")+task.FileName).Style(
							s.Grow(1),
							s.FontSize(12),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Accent),
						)
						ui.PrimaryButton(st.T("保存为此视频独立配置", "Save Task Config")).OnClick(func() {
							st.SaveEditingTaskConfig()
						})
						if task.HasCustomConfig {
							ui.Button(st.T("恢复全局配置", "Reset to Global")).OnClick(func() {
								st.ClearTaskCustomConfig(tid)
							})
						}
						ui.Button(st.T("退出编辑", "Cancel")).OnClick(func() {
							st.CancelEditingTaskConfig()
						})
					})
				})

				// Sub-tab bar + Grouped Preset Manager (stacked cleanly so split pane never clips controls)
				ui.Column().Style(cardStyle()).Children(func() {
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
						ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
							for _, tb := range tabs {
								t := tb
								bg := colNeutralBg
								fg := colNeutralText
								if cur == t.id {
									bg = s.Palette.Selection
									fg = s.Palette.Accent
								}
								ui.ButtonBase().Style(
									s.PaddingX(12),
									s.PaddingY(6),
									s.Radius(8),
									s.Cursor(s.CursorPointer),
									s.Background(bg),
								).OnClick(func() {
									st.ConfigTab.Set(t.id)
								}).Children(func() {
									ui.Text(t.label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(fg))
								})
							}
						})
					})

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

						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
							ui.Text(st.T("预设", "Preset")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
							ui.Box().Style(s.Width(240)).Children(func() {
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
								ui.TextInput(st.NewPresetName).Placeholder(st.T("新预设名称（如：B站 1080p60）", "Preset name...")).Style(s.Width(200))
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
			})
		})
	}

	rightPane := func() {
		renderPinnedCommandInspector(st)
	}

	ui.Split(st.ConfigSplitWidth, leftPane, rightPane).
		Second().
		Reset(320).
		Limits(ui.SplitLimits{FirstMin: 460, SecondMin: 260, SecondMax: 520}).
		Collapsed(st.ConfigPreviewHidden).
		Label(st.T("调整命令预览面板宽度", "Resize command preview pane")).
		Style(s.Width(s.Fill), s.Height(s.Fill))
}

// renderPinnedCommandInspector renders the persistent right-side split pane with live FFmpeg command,
// conflict validation status, active summary pills, and quick actions.
func renderPinnedCommandInspector(st *AppState) {
	ui.ScrollView().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(colSidebarBg),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(18), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(st.T("实时命令与规则校验", "Live Command Inspector")).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				ui.Button(st.T("收起", "Hide")).OnClick(func() {
					st.ConfigPreviewHidden.Set(true)
				})
			})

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

				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					// Active config summary badges
					var chips []string
					if vc := cfg.Transcode.VideoCodec; vc != "" {
						chips = append(chips, "V:"+vc)
					}
					if ac := cfg.Transcode.AudioCodec; ac != "" {
						chips = append(chips, "A:"+ac)
					}
					if cfg.Transcode.QualityMode != "" && cfg.Transcode.QualityValue > 0 {
						chips = append(chips, strings.ToUpper(cfg.Transcode.QualityMode)+" "+st.QualityValue.Get())
					} else if cfg.Transcode.VideoBitrate != "" {
						chips = append(chips, cfg.Transcode.VideoBitrate)
					}
					if ext := cfg.Transcode.OutputExtension; ext != "" {
						chips = append(chips, ext)
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
						for _, ch := range chips {
							ui.Box().Style(s.PaddingX(8), s.PaddingY(2), s.Radius(999), s.Background(colNeutralBg)).Children(func() {
								ui.Text(ch).Style(s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(colNeutralText))
							})
						}
					})

					// Validation status banner
					switch {
					case errMsg != "":
						ui.Box().Style(s.Width(s.Fill), s.Padding(10), s.Radius(8), s.Background(colDangerBg)).Children(func() {
							ui.Text(st.T("参数冲突：", "Conflict: ") + errMsg).Style(s.FontSize(11), s.TextColor(colDangerText))
						})
					case len(val.Warnings) > 0:
						ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(4), s.Radius(8), s.Background(colWarnBg)).Children(func() {
							ui.Text(st.T("规则提示", "Validation Notes")).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colWarnText))
							for _, w := range val.Warnings {
								ui.Text("• " + w.Message).Style(s.FontSize(11), s.TextColor(colWarnText))
							}
						})
					default:
						ui.Box().Style(s.Width(s.Fill), s.PaddingX(10), s.PaddingY(6), s.Radius(8), s.Background(colSuccessBg)).Children(func() {
							ui.Text(st.T("✓ 参数校验通过，无冲突", "✓ Parameters valid, no conflicts")).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colSuccessText))
						})
					}

					// Live monospace FFmpeg command block
					if cmdText != "" && errMsg == "" {
						ui.Box().Style(
							s.Width(s.Fill),
							s.Padding(12),
							s.Radius(8),
							s.BorderWidth(1),
							s.BorderStyle(s.Solid),
							s.BorderColor(s.Palette.Border),
							s.Background(colCodeBg),
						).Children(func() {
							ui.Text(cmdText).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
						})
					}

					// Quick actions pinned right under the command
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
						if cmdText != "" && errMsg == "" {
							ui.PrimaryButton(st.T("复制命令", "Copy Command")).OnClick(func() {
								st.CopyText(cmdText, st.T("已复制命令到剪贴板", "Command copied to clipboard"))
							})
						}
						if st.PreviewRunning.Get() {
							ui.Button(st.T("试压中…", "Previewing...")).Disabled(true)
						} else {
							ui.Button(st.T("试压 15s", "15s Preview")).OnClick(func() {
								st.RunPreviewClip("")
							})
						}
						ui.Button(st.T("去队列运行", "Go to Queue")).OnClick(func() {
							st.Page.Set("queue")
						})
					})

					ui.Text(st.T("提示：可拖动左侧分割线调整预览面板宽度，双击分割线重置。", "Tip: drag the divider to resize this pane; double-click to reset.")).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			})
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
						OnSelect: func(val string) {
							st.OnOutputExtChange(val)
						},
						EmptyHint: st.T("将使用自定义封装扩展名", "Will use custom container extension"),
					})
				})
			})

			// Reactive dependent fields with codec-aware compatibility guards
			ui.Dynamic(func() {
				vc := strings.ToLower(strings.TrimSpace(st.VideoCodec.Get()))
				ac := strings.ToLower(strings.TrimSpace(st.AudioCodec.Get()))
				qm := strings.TrimSpace(st.QualityMode.Get())
				videoDisabled := vc == "copy" || vc == "none"
				audioBitrateDisabled := ac == "copy" || ac == "none" || ffmpeg.IsLosslessAudioCodec(ac)
				spec, hasSpec := ffmpeg.GetVideoCodecSpec(vc)
				presetDisabled := videoDisabled || (hasSpec && spec.PresetKind == "none")

				presetHint := ""
				if !videoDisabled && hasSpec && spec.PresetKind == "none" {
					presetHint = st.T("当前编码器不使用 -preset 参数", "Not used by this encoder")
				}
				audioBrHint := ""
				if ffmpeg.IsLosslessAudioCodec(ac) {
					audioBrHint = st.T("无损音频编码不使用码率", "Lossless audio ignores bitrate")
				}

				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					// Row 2: Quality Mode, Quality Value, Speed Preset, Pixel Format
					ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						fieldCol(st.T("质量模式", "Quality Mode"), func() {
							GroupedCombo(st.QualityMode, qualityModeGroupsForCodec(st, vc), GroupedComboOptions{
								Placeholder: "crf / cq / qp / q",
								Disabled:    videoDisabled,
								OnSelect: func(val string) {
									st.OnQualityModeChange(val)
								},
							})
						})
						fieldCol(st.T("质量值 (CRF/CQ)", "Quality Value"), func() {
							in := ui.TextInput(st.QualityValue).Placeholder("23")
							if videoDisabled || qm == "" {
								in.Disabled(true)
							}
						})
						fieldColHint(st.T("编码速度预设", "Speed Preset"), presetHint, func() {
							GroupedCombo(st.SpeedPreset, speedPresetGroupsForCodec(st, vc), GroupedComboOptions{
								Placeholder: "medium / p4 / 6",
								Disabled:    presetDisabled,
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
								Placeholder: st.T("留空走恒定质量，或如 5M", "Empty for CRF, or 5M"),
								Disabled:    videoDisabled,
								OnSelect: func(val string) {
									st.OnVideoBitrateChange(val)
								},
								EmptyHint: st.T("将使用自定义视频码率", "Will use custom video bitrate"),
							})
						})
						fieldColHint(st.T("音频码率", "Audio Bitrate"), audioBrHint, func() {
							GroupedCombo(st.AudioBitrate, audioBitrateGroups(st), GroupedComboOptions{
								Placeholder: "192k",
								Disabled:    audioBitrateDisabled,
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
					ui.Button(st.T("浮窗预览样片", "Preview Clip")).OnClick(func() {
						st.OpenPreviewModal(lastPath, "")
					})
					ui.Button(st.T("外部打开样片", "Open External")).OnClick(func() {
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
		ui.Text(st.T("滤镜执行顺序：裁剪 → 缩放 → 旋转 → 变速 → 水印；横竖屏转换与旋转/裁剪/水印互斥。", "Filter order: Crop → Scale → Rotate → Speed → Watermark. Aspect Convert is mutually exclusive with Rotate/Crop/Watermark.")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))

		ui.Dynamic(func() {
			vc := strings.ToLower(strings.TrimSpace(st.VideoCodec.Get()))
			ac := strings.ToLower(strings.TrimSpace(st.AudioCodec.Get()))
			aspect := strings.TrimSpace(st.AspectConvert.Get())
			rot := strings.TrimSpace(st.Rotate.Get())
			crop := strings.TrimSpace(st.Crop.Get())
			wm := strings.TrimSpace(st.WatermarkPath.Get())
			loudnormOn := st.AudioNormalize.Get()

			videoCopyOrNone := vc == "copy" || vc == "none"
			audioCopyOrNone := ac == "copy" || ac == "none"
			hasAspect := aspect != ""
			hasBasicVideoFilters := rot != "" || crop != "" || wm != ""
			needBgImg := aspect == "H2V-I" || aspect == "V2H-I"

			rotateHint := st.T("顺/逆时针旋转画面，适合修正横竖拍方向", "Rotate frame CW/CCW")
			if hasAspect {
				rotateHint = st.T("已启用横竖屏转换，旋转已自动禁用", "Disabled while Aspect Convert is active")
			}
			aspectHint := st.T("16:9 与 9:16 互转（支持黑边/模糊/背景图）", "Convert 16:9 ↔ 9:16 (black/blur/image)")
			if hasBasicVideoFilters {
				aspectHint = st.T("已设置旋转/裁剪/水印，横竖屏转换已禁用", "Disabled while Rotate/Crop/Watermark is set")
			}
			cropHint := st.T("格式 宽:高:左X:上Y，如 1920:1080:0:0", "W:H:X:Y pixels, e.g. 1920:1080:0:0")
			if hasAspect {
				cropHint = st.T("与横竖屏转换互斥，已禁用", "Disabled while Aspect Convert is active")
			}
			volHint := st.T("1.0 为原音量，1.5 放大 50%，0.5 减半", "1.0 = original, 1.5 = +50%")
			if audioCopyOrNone {
				volHint = st.T("音频为 copy/none 时音量滤镜不生效", "Disabled when audio is copy/none")
			} else if loudnormOn {
				volHint = st.T("已启用响度归一化，音量倍率自动禁用", "Disabled when loudnorm is enabled")
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				// Alert if video codec is copy/none so user knows video filters require re-encoding
				if videoCopyOrNone {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Align(s.Center),
						s.Gap(8),
						s.PaddingX(10),
						s.PaddingY(7),
						s.Radius(8),
						s.Background(colWarnBg),
					).Children(func() {
						ui.Text(st.T("当前视频编码器为 copy 或 none，画面滤镜与画幅转换不会生效（滤镜需要重新编码）。", "Video codec is copy/none; video filters require re-encoding to take effect.")).Style(s.Grow(1), s.FontSize(11), s.TextColor(colWarnText))
						ui.Button(st.T("切换为 libx264", "Switch to libx264")).OnClick(func() {
							st.VideoCodec.Set("libx264")
							st.OnVideoCodecChange("libx264")
						})
					})
				}

				// Row 1: Rotate, Aspect Convert, Target Resolution, Crop
				ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					fieldColHint(st.T("画面旋转", "Rotate"), rotateHint, func() {
						GroupedCombo(st.Rotate, rotateGroups(st), GroupedComboOptions{
							Placeholder: st.T("不旋转", "None"),
							Disabled:    videoCopyOrNone || hasAspect,
							OnSelect: func(val string) {
								st.OnRotateChange(val)
							},
						})
					})
					fieldColHint(st.T("横竖屏转换 (6模式)", "Aspect Convert"), aspectHint, func() {
						GroupedCombo(st.AspectConvert, aspectConvertGroups(st), GroupedComboOptions{
							Placeholder: st.T("不转换（如 H2V-T 模糊背景）", "None (e.g. H2V-T blur)"),
							Disabled:    videoCopyOrNone || hasBasicVideoFilters,
							OnSelect: func(val string) {
								st.OnAspectConvertChange(val)
							},
						})
					})
					fieldColHint(st.T("目标画幅 (横竖屏转换用)", "Target Canvas"), st.T("横转竖常用 1080x1920，竖转横常用 1920x1080", "1080x1920 for H2V, 1920x1080 for V2H"), func() {
						GroupedCombo(st.TargetResolution, resolutionGroups(st), GroupedComboOptions{
							Placeholder: "1080x1920",
							Disabled:    videoCopyOrNone || !hasAspect,
						})
					})
					fieldColHint(st.T("画面裁剪 (Crop)", "Crop"), cropHint, func() {
						in := ui.TextInput(st.Crop).Placeholder("1920:1080:0:0")
						if videoCopyOrNone || hasAspect {
							in.Disabled(true)
						}
					})
				})

				// Row 2: Background Image, Watermark Image, Watermark Pos, Margin
				ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					bgHint := st.T("仅 H2V-I / V2H-I 背景图模式需要", "Required only for H2V-I / V2H-I")
					fieldColHint(st.T("自定义背景图", "Background Image"), bgHint, func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
							in := ui.TextInput(st.BgImagePath).Style(s.Grow(1))
							btn := ui.Button(st.T("浏览", "Browse")).OnClick(func() {
								st.PickFile(st.T("选择背景图片", "Select Background Image"), func(path string) {
									st.BgImagePath.Set(path)
								})
							})
							if videoCopyOrNone || !needBgImg {
								in.Disabled(true)
								btn.Disabled(true)
							}
						})
					})
					wmHint := st.T("支持透明 PNG / JPG 角标，与横竖屏转换互斥", "PNG/JPG overlay; mutually exclusive with Aspect Convert")
					fieldColHint(st.T("水印图片", "Watermark Image"), wmHint, func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
							in := ui.TextInput(st.WatermarkPath).Style(s.Grow(1))
							btn := ui.Button(st.T("浏览", "Browse")).OnClick(func() {
								st.PickFile(st.T("选择水印图片", "Select Watermark Image"), func(path string) {
									st.WatermarkPath.Set(path)
								})
							})
							if videoCopyOrNone || hasAspect {
								in.Disabled(true)
								btn.Disabled(true)
							}
						})
					})
					fieldColHint(st.T("水印位置", "Watermark Pos"), st.T("水印贴边停靠的四角位置", "Corner anchor position"), func() {
						GroupedCombo(st.WatermarkPosition, watermarkPosGroups(st), GroupedComboOptions{
							Placeholder: "bottom-right",
							Disabled:    videoCopyOrNone || hasAspect,
						})
					})
					fieldColHint(st.T("水印边距 (px)", "Margin (px)"), st.T("水印距画面边缘的像素间距", "Padding from frame edges"), func() {
						in := ui.TextInput(st.WatermarkMargin)
						if videoCopyOrNone || hasAspect {
							in.Disabled(true)
						}
					})
				})

				ui.Divider()

				// Row 3: Speed, Volume, Loudnorm, Target LUFS
				ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					fieldColHint(st.T("倍速播放 (Speed)", "Playback Speed"), st.T("0.25–4.0 同步变速音视频（0.5–2.0 最稳定）", "0.25–4.0 sync A/V speed (0.5–2.0 safest)"), func() {
						GroupedCombo(st.Speed, speedGroups(st), GroupedComboOptions{
							Placeholder: st.T("原速，或如 1.25", "1.0 or e.g. 1.25"),
							Disabled:    videoCopyOrNone,
						})
					})
					fieldColHint(st.T("音量倍率 (Volume)", "Volume Multiplier"), volHint, func() {
						GroupedCombo(st.Volume, volumeGroups(st), GroupedComboOptions{
							Placeholder: st.T("原音量，或如 1.5", "1.0 or e.g. 1.5"),
							Disabled:    audioCopyOrNone || loudnormOn,
						})
					})
					fieldColHint(st.T("响度归一化 (EBU R128)", "Loudnorm"), st.T("自动拉齐整体音量，开启后替代音量倍率", "Auto-levels loudness; overrides Volume"), func() {
						sw := ui.Switch(st.AudioNormalize, st.T("启用 loudnorm", "Enable loudnorm"))
						if audioCopyOrNone {
							sw.Disabled(true)
						}
					})
					fieldColHint(st.T("目标响度 (LUFS)", "Target LUFS"), st.T("数值越接近 0 越响（-14 流媒体 / -16 通用）", "Closer to 0 = louder (-14 web / -16 general)"), func() {
						GroupedCombo(st.TargetLoudness, loudnessGroups(st), GroupedComboOptions{
							Placeholder: "-16",
							Disabled:    audioCopyOrNone || !loudnormOn,
						})
					})
				})
			})
		})
	})
}

func renderClipTab(st *AppState) {
	renderClipWorkbench(st)
}

func fieldCol(label string, control func()) {
	fieldColHint(label, "", control)
}

func fieldColHint(label, hint string, control func()) {
	ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
		control()
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
		}
	})
}
