package uiapp

import (
	"fmt"
	"path/filepath"
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderCustomCommandPage(st *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(
			st.T("自定义 FFmpeg 参数 & 媒体探测器", "Custom FFmpeg Command & Media Inspector"),
			st.T("自动拆分输入侧与输出侧参数，同时内置 ffprobe 流信息解析器（支持解析视图与原始 JSON）。", "Auto-splits input/output flags and includes an ffprobe stream inspector with Parsed and Raw JSON views."),
		)

		ui.Column().Style(cardStyle()).Children(func() {
			pathPickerRow(st, st.T("输入文件", "Input File"), st.CustomInputPath, false)

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("原始 FFmpeg 参数", "Raw FFmpeg Arguments"), func() {
					ui.TextInput(st.CustomRawArgs)
				})
				fieldCol(st.T("输出扩展名", "Output Extension"), func() {
					GroupedCombo(st.CustomOutputExt, outputExtGroups(st), GroupedComboOptions{
						Placeholder: ".mp4 / .mkv / .gif",
					})
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.PrimaryButton(st.T("加入自定义命令队列", "Enqueue Custom Task")).OnClick(func() {
					inPath := strings.TrimSpace(st.CustomInputPath.Get())
					if inPath == "" {
						st.NotifyError(st.T("请先选择输入文件", "Please select an input file first"))
						return
					}
					if strings.TrimSpace(st.CustomRawArgs.Get()) == "" {
						st.NotifyError(st.T("请输入 FFmpeg 参数", "Please enter FFmpeg arguments"))
						return
					}
					cfg := buildCustomConfig(st)
					st.EnqueueSpecialTask(inPath, cfg, "ffmpeg", st.T("已添加自定义命令任务到队列", "Custom command task enqueued"))
				})
				ui.Button(st.T("探测该文件信息", "Inspect Input File")).OnClick(func() {
					inPath := strings.TrimSpace(st.CustomInputPath.Get())
					if inPath == "" {
						st.NotifyError(st.T("请先选择输入文件", "Please select an input file first"))
						return
					}
					st.InspectFile(inPath)
				})
			})
		})

		// Live Preview with Copy
		ui.Dynamic(func() {
			cfg := buildCustomConfig(st)
			sample := strings.TrimSpace(st.CustomInputPath.Get())
			if sample == "" {
				sample = "input.mp4"
			}
			res, err := ffmpeg.BuildCommandWithDuration("ffmpeg", sample, "", cfg, 0, true)
			cmdText, errMsg := "", ""
			if err != nil {
				errMsg = err.Error()
			} else {
				cmdText = res.Command
			}
			commandPreviewCard(st, st.T("实时自定义命令预览", "Live Custom Command Preview"), cmdText, errMsg, "")
		})

		// P1 Media Inspector (ffprobe) Panel
		renderMediaInspectorCard(st)
	})
}

func renderMediaInspectorCard(st *AppState) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(st.T("媒体信息探测器 (ffprobe)", "Media Inspector (ffprobe)")).Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Dynamic(func() {
				mode := st.ProbeViewMode.Get()
				for _, tb := range []struct {
					id    string
					label string
				}{
					{"parsed", st.T("解析视图", "Parsed")},
					{"raw", st.T("原始 JSON", "Raw JSON")},
				} {
					t := tb
					bg := colNeutralBg
					fg := colNeutralText
					if mode == t.id {
						bg = s.Palette.Selection
						fg = s.Palette.Accent
					}
					ui.ButtonBase().Style(
						s.PaddingX(10),
						s.PaddingY(4),
						s.Radius(6),
						s.Cursor(s.CursorPointer),
						s.Background(bg),
					).OnClick(func() {
						st.ProbeViewMode.Set(t.id)
					}).Children(func() {
						ui.Text(t.label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(fg))
					})
				}
			})
		})

		// File picker + drop zone for ffprobe
		ui.Box().Style(s.Width(s.Fill)).OnFileDrop(func(files []string) {
			if len(files) > 0 {
				st.InspectFile(files[0])
			}
		}).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.TextInput(st.ProbePath).Placeholder(st.T("拖入或选择任意音视频文件以探测编码、分辨率、帧率与音轨…", "Drop or pick any media file to inspect streams...")).Style(s.Grow(1))
				ui.Button(st.T("选择文件", "Browse")).OnClick(func() {
					st.PickFile(st.T("选择要探测的媒体文件", "Select Media File to Inspect"), func(path string) {
						st.InspectFile(path)
					})
				})
				ui.PrimaryButton(st.T("立即探测", "Inspect")).OnClick(func() {
					st.InspectFile(st.ProbePath.Get())
				})
			})
		})

		ui.Dynamic(func() {
			_ = st.ProbeRevision.Get()
			if st.ProbeLoading.Get() {
				ui.Text(st.T("正在调用 ffprobe 解析流信息…", "Running ffprobe...")).Style(s.FontSize(12), s.TextColor(colInfoText))
				return
			}
			if errMsg := st.ProbeError.Get(); errMsg != "" {
				ui.Box().Style(s.Width(s.Fill), s.Padding(10), s.Radius(8), s.Background(colDangerBg)).Children(func() {
					ui.Text(errMsg).Style(s.FontSize(12), s.TextColor(colDangerText))
				})
				return
			}

			det := st.ProbeResult()
			if det == nil {
				ui.Text(st.T("提示：也可在「任务队列」的任意任务行点击「探测」按钮直接加载。", "Tip: you can also click 'Inspect' on any task in the Task Queue.")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				return
			}

			if st.ProbeViewMode.Get() == "raw" {
				ui.Shortcut(ui.Cmd, ui.KeyF, func() {
					st.ProbeFindOpen.Set(true)
				})
				hl := &ui.TextHighlight{
					Terms: func() []string {
						q := strings.TrimSpace(st.ProbeFindQuery.Get())
						if q == "" {
							return nil
						}
						return []string{q}
					},
					Current: func() int { return st.ProbeFindMatch.Get() },
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text(st.T("ffprobe 原始 JSON 输出（支持 Cmd+F 检索高亮）", "Raw ffprobe JSON (Cmd+F to search)")).Style(s.Grow(1), s.FontSize(12), s.FontWeight(s.Semibold))
						ui.Button(st.T("搜索 JSON", "Find")).OnClick(func() {
							st.ProbeFindOpen.Update(func(v bool) bool { return !v })
						})
						ui.Button(st.T("复制完整 JSON", "Copy Full JSON")).OnClick(func() {
							st.CopyText(det.RawJSON, st.T("已复制完整 ffprobe JSON", "Copied full ffprobe JSON"))
						})
					})
					ui.FindBar(st.ProbeFindOpen, st.ProbeFindQuery, hl.Count, st.ProbeFindMatch)
					ui.ScrollView().Style(
						s.Width(s.Fill),
						s.Height(320),
						s.Padding(10),
						s.Radius(8),
						s.BorderWidth(1),
						s.BorderStyle(s.Solid),
						s.BorderColor(s.Palette.Border),
						s.Background(colCodeBg),
					).Children(func() {
						ui.Text(det.RawJSON).HighlightText(hl).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.Text))
					})
				})
				return
			}

			// Parsed View: Structured File Overview + Clear Per-Stream Cards (Type, Codec/Encoder, Specs)
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				sum := det.Summary
				brKbps := sum.BitRate / 1000

				var vCount, aCount, sCount, oCount int
				for _, strm := range det.Streams {
					switch strm.CodecType {
					case "video":
						vCount++
					case "audio":
						aCount++
					case "subtitle":
						sCount++
					default:
						oCount++
					}
				}
				streamCounts := fmt.Sprintf(st.T("%d 视频 · %d 音频 · %d 字幕", "%d Video · %d Audio · %d Sub"), vCount, aCount, sCount)
				if oCount > 0 {
					streamCounts += fmt.Sprintf(st.T(" · %d 其他", " · %d Other"), oCount)
				}

				extLabel := strings.ToUpper(strings.TrimPrefix(filepath.Ext(sum.FilePath), "."))
				formatLabel := sum.FormatName
				if sum.FormatLongName != "" {
					formatLabel = sum.FormatLongName
				}
				if extLabel != "" {
					formatLabel = extLabel + " (" + formatLabel + ")"
				}

				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(12),
					s.Gap(6),
					s.Radius(8),
					s.Background(colNeutralBg),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text(filepath.Base(sum.FilePath)).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
						ui.Button(st.T("复制 JSON", "Copy JSON")).OnClick(func() {
							st.CopyText(det.RawJSON, st.T("已复制 ffprobe JSON", "Copied ffprobe JSON"))
						})
					})
					ui.Text(fmt.Sprintf(
						st.T("容器类型：%s", "Container: %s"),
						formatLabel,
					)).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
					metaLine := fmt.Sprintf(
						st.T("时长：%s  ·  体积：%s  ·  总码率：%d kbps  ·  流构成：%s", "Duration: %s  ·  Size: %s  ·  Bitrate: %d kbps  ·  Streams: %s"),
						FormatClipTimestamp(sum.DurationSeconds), formatBytes(sum.SizeBytes), brKbps, streamCounts,
					)
					if sum.Encoder != "" {
						metaLine += fmt.Sprintf(st.T("  ·  封装工具：%s", "  ·  Muxer: %s"), sum.Encoder)
					}
					ui.Text(metaLine).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})

				for _, strm := range det.Streams {
					si := strm
					var typeLabel string
					pillBg := colNeutralBg
					pillFg := colNeutralText
					switch si.CodecType {
					case "video":
						typeLabel = fmt.Sprintf(st.T("视频流 #%d", "Video #%d"), si.Index)
						pillBg = colInfoBg
						pillFg = colInfoText
					case "audio":
						typeLabel = fmt.Sprintf(st.T("音频流 #%d", "Audio #%d"), si.Index)
						pillBg = colSuccessBg
						pillFg = colSuccessText
					case "subtitle":
						typeLabel = fmt.Sprintf(st.T("字幕流 #%d", "Subtitle #%d"), si.Index)
						pillBg = colWarnBg
						pillFg = colWarnText
					default:
						rawType := si.CodecType
						if rawType == "" {
							rawType = st.T("未知", "Unknown")
						}
						typeLabel = fmt.Sprintf(st.T("数据流 (%s) #%d", "Data (%s) #%d"), rawType, si.Index)
					}

					// Build explicit codec/encoder label
					codecDisplay := strings.ToUpper(si.CodecName)
					if codecDisplay == "" {
						if si.CodecTag != "" {
							codecDisplay = si.CodecTag
						} else {
							codecDisplay = st.T("未标注", "Unknown")
						}
					}
					var codecExtras []string
					if si.CodecTag != "" && !strings.EqualFold(si.CodecTag, si.CodecName) {
						codecExtras = append(codecExtras, si.CodecTag)
					}
					if si.Profile != "" {
						codecExtras = append(codecExtras, si.Profile)
					}
					if len(codecExtras) > 0 {
						codecDisplay += " (" + strings.Join(codecExtras, " · ") + ")"
					}
					if si.CodecLongName != "" {
						codecDisplay += " — " + si.CodecLongName
					}

					var specs []string
					switch si.CodecType {
					case "video":
						if si.Width > 0 && si.Height > 0 {
							specs = append(specs, fmt.Sprintf(st.T("分辨率 %dx%d", "Res %dx%d"), si.Width, si.Height))
						}
						if fps := ffmpeg.FormatFPS(si.FPS); fps != "" {
							specs = append(specs, st.T("帧率 ", "FPS ")+fps+" fps")
						}
						if si.PixFmt != "" {
							specs = append(specs, st.T("像素格式 ", "PixFmt ")+si.PixFmt)
						}
						if si.ColorSpace != "" {
							specs = append(specs, st.T("色彩 ", "Color ")+si.ColorSpace)
						}
						if si.BitRate > 0 {
							specs = append(specs, fmt.Sprintf(st.T("码率 %d kbps", "Bitrate %d kbps"), si.BitRate/1000))
						}
					case "audio":
						if si.SampleRate != "" {
							specs = append(specs, st.T("采样率 ", "Rate ")+si.SampleRate+" Hz")
						}
						if si.ChannelLayout != "" {
							ch := si.ChannelLayout
							if si.Channels > 0 {
								ch = fmt.Sprintf("%s (%dch)", ch, si.Channels)
							}
							specs = append(specs, st.T("声道 ", "Channels ")+ch)
						} else if si.Channels > 0 {
							specs = append(specs, fmt.Sprintf(st.T("声道 %dch", "Channels %dch"), si.Channels))
						}
						if si.BitRate > 0 {
							specs = append(specs, fmt.Sprintf(st.T("码率 %d kbps", "Bitrate %d kbps"), si.BitRate/1000))
						}
						if si.Language != "" {
							specs = append(specs, st.T("语言 ", "Lang ")+si.Language)
						}
					case "subtitle":
						if si.Language != "" {
							specs = append(specs, st.T("语言 ", "Lang ")+si.Language)
						}
						if si.Title != "" {
							specs = append(specs, st.T("标题 ", "Title ")+si.Title)
						}
					default:
						if si.Title != "" {
							specs = append(specs, st.T("标题 ", "Title ")+si.Title)
						}
						if si.Language != "" {
							specs = append(specs, st.T("语言 ", "Lang ")+si.Language)
						}
					}

					ui.Column().Style(
						s.Width(s.Fill),
						s.Gap(4),
						s.PaddingX(12),
						s.PaddingY(8),
						s.Radius(8),
						s.BorderWidth(1),
						s.BorderStyle(s.Solid),
						s.BorderColor(s.Palette.Border),
						s.Background(s.Palette.Surface),
					).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
							ui.Box().Style(s.PaddingX(8), s.PaddingY(2), s.Radius(999), s.Background(pillBg)).Children(func() {
								ui.Text(typeLabel).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(pillFg))
							})
							ui.Text(st.T("编码器：", "Codec: ")+codecDisplay).Style(s.Grow(1), s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
						})
						if len(specs) > 0 {
							ui.Text(strings.Join(specs, "  ·  ")).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						}
					})
				}
			})
		})
	})
}

func buildCustomConfig(st *AppState) model.TaskConfig {
	cfg := st.CurrentConfig()
	cfg.CustomCommand = &model.CustomCommandConfig{
		RawArgs:         strings.TrimSpace(st.CustomRawArgs.Get()),
		OutputExtension: strings.TrimSpace(st.CustomOutputExt.Get()),
	}
	return cfg
}
