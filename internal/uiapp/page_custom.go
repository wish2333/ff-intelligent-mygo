package uiapp

import (
	"fmt"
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

			// Parsed View: Format summary + Stream cards
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				sum := det.Summary
				brKbps := sum.BitRate / 1000
				ui.Box().Style(
					s.Width(s.Fill),
					s.Padding(10),
					s.Radius(8),
					s.Background(colNeutralBg),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Text(fmt.Sprintf(
							st.T("封装：%s  ·  时长：%.2fs  ·  体积：%s  ·  总码率：%d kbps", "Format: %s  ·  Duration: %.2fs  ·  Size: %s  ·  Bitrate: %d kbps"),
							sum.FormatName, sum.DurationSeconds, formatBytes(sum.SizeBytes), brKbps,
						)).Style(s.Grow(1), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
						ui.Button(st.T("复制 JSON", "Copy JSON")).OnClick(func() {
							st.CopyText(det.RawJSON, st.T("已复制 ffprobe JSON", "Copied ffprobe JSON"))
						})
					})
				})

				for _, strm := range det.Streams {
					si := strm
					var badgeLabel string
					var details []string
					switch si.CodecType {
					case "video":
						badgeLabel = fmt.Sprintf(st.T("视频流 #%d", "Video #%d"), si.Index)
						details = append(details, si.CodecName)
						if si.Profile != "" {
							details = append(details, si.Profile)
						}
						if si.Width > 0 && si.Height > 0 {
							details = append(details, fmt.Sprintf("%dx%d", si.Width, si.Height))
						}
						if si.FPS != "" && si.FPS != "0/0" {
							details = append(details, si.FPS+" fps")
						}
						if si.PixFmt != "" {
							details = append(details, si.PixFmt)
						}
						if si.ColorSpace != "" {
							details = append(details, si.ColorSpace)
						}
						if si.BitRate > 0 {
							details = append(details, fmt.Sprintf("%d kbps", si.BitRate/1000))
						}
					case "audio":
						badgeLabel = fmt.Sprintf(st.T("音频流 #%d", "Audio #%d"), si.Index)
						details = append(details, si.CodecName)
						if si.SampleRate != "" {
							details = append(details, si.SampleRate+" Hz")
						}
						if si.ChannelLayout != "" {
							details = append(details, si.ChannelLayout)
						} else if si.Channels > 0 {
							details = append(details, fmt.Sprintf("%d ch", si.Channels))
						}
						if si.BitRate > 0 {
							details = append(details, fmt.Sprintf("%d kbps", si.BitRate/1000))
						}
						if si.Language != "" {
							details = append(details, "lang:"+si.Language)
						}
					case "subtitle":
						badgeLabel = fmt.Sprintf(st.T("字幕流 #%d", "Subtitle #%d"), si.Index)
						details = append(details, si.CodecName)
						if si.Language != "" {
							details = append(details, "lang:"+si.Language)
						}
						if si.Title != "" {
							details = append(details, si.Title)
						}
					default:
						badgeLabel = fmt.Sprintf("%s #%d", si.CodecType, si.Index)
						details = append(details, si.CodecName)
					}

					ui.Row().Style(
						s.Width(s.Fill),
						s.Align(s.Center),
						s.Gap(10),
						s.PaddingX(10),
						s.PaddingY(7),
						s.Radius(8),
						s.BorderWidth(1),
						s.BorderStyle(s.Solid),
						s.BorderColor(s.Palette.Border),
						s.Background(s.Palette.Surface),
					).Children(func() {
						ui.Badge(badgeLabel)
						ui.Text(strings.Join(details, "  ·  ")).Style(s.Grow(1), s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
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
