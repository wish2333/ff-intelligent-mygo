package uiapp

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderMergePage(st *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(
			st.T("多视频合并", "Video Merge"),
			st.T("支持批量拖入与上下重排片段顺序，自动拼接片头片尾，兼容无损与跨规格重编码合并。", "Drop and reorder clips, prepend/append intro & outro, and choose lossless or filter_complex merge."),
		)

		// Merge File List & Ordering
		ui.Box().
			Style(cardStyle()).
			OnFileDrop(func(files []string) {
				if len(files) > 0 {
					cur := append([]string(nil), st.MergeFiles.Get()...)
					cur = append(cur, files...)
					st.MergeFiles.Set(cur)
					st.ToastMsg.Set(fmt.Sprintf(st.T("已添加 %d 个合并片段", "Added %d clips to merge list"), len(files)))
				}
			}).
			Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(st.T("多视频合并列表（支持拖入与上下重排）", "Video Merge List (Drop & Reorder)")).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Semibold))
					ui.PrimaryButton(st.T("添加视频片段", "Add Clips")).OnClick(func() {
						st.PickFiles(st.T("选择要合并的视频文件", "Select Video Clips to Merge"), true, func(files []string) {
							cur := append([]string(nil), st.MergeFiles.Get()...)
							cur = append(cur, files...)
							st.MergeFiles.Set(cur)
						})
					})
					ui.Button(st.T("清空列表", "Clear List")).OnClick(func() {
						st.MergeFiles.Set([]string{})
					})
				})

				ui.Dynamic(func() {
					files := st.MergeFiles.Get()
					if len(files) == 0 {
						ui.Column().Style(
							s.Width(s.Fill),
							s.Padding(24),
							s.Gap(6),
							s.Align(s.Center),
							s.Radius(8),
							s.BorderWidth(1),
							s.BorderStyle(s.Dashed),
							s.BorderColor(s.Palette.BorderStrong),
							s.Background(colDropBg),
						).Children(func() {
							ui.Text(st.T("将多个视频片段拖入此处，或点击「添加视频片段」", "Drop multiple video clips here, or click 'Add Clips'")).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
							ui.Text(st.T("建议至少添加 2 个视频文件，支持上移/下移调整拼接顺序", "Add at least 2 clips; reorder freely with Up / Down controls")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						})
						return
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						for i, f := range files {
							idx := i
							filePath := f
							ui.Row().Style(
								s.Width(s.Fill),
								s.Align(s.Center),
								s.PaddingX(10),
								s.PaddingY(8),
								s.Gap(8),
								s.Radius(8),
								s.Background(colCodeBg),
							).Children(func() {
								ui.Box().Style(s.PaddingX(8), s.PaddingY(2), s.Radius(999), s.Background(s.Palette.Selection)).Children(func() {
									ui.Text(fmt.Sprintf("#%d", idx+1)).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
								})
								ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
									ui.Text(filepath.Base(filePath)).Style(s.FontSize(13), s.FontWeight(s.Semibold))
									ui.Text(filePath).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
								})
								ui.Button(st.T("上移", "Up")).OnClick(func() {
									st.MoveMergeFile(idx, -1)
								})
								ui.Button(st.T("下移", "Down")).OnClick(func() {
									st.MoveMergeFile(idx, 1)
								})
								ui.Button(st.T("移除", "Remove")).OnClick(func() {
									st.RemoveMergeFile(idx)
								})
							})
						}
					})
				})
			})

		// Merge Options + Intro / Outro
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(st.T("合并模式与片头/片尾", "Merge Mode & Intro / Outro")).Style(s.FontSize(14), s.FontWeight(s.Semibold))

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("合并模式", "Merge Mode"), func() {
					ui.SelectNamed(st.MergeMode, []string{"ts_concat", "concat_protocol", "filter_complex"}, func(v string) string {
						switch v {
						case "concat_protocol":
							return st.T("Concat 协议 (高速无损)", "Concat Protocol (Fast Copy)")
						case "filter_complex":
							return st.T("Filter Complex (跨分辨率/帧率重编码)", "Filter Complex (Re-encode)")
						default:
							return st.T("TS Concat (通用无损合并)", "TS Concat (Demuxer)")
						}
					})
				})
				fieldCol(st.T("统一目标分辨率 (filter_complex)", "Target Resolution"), func() {
					ui.TextInput(st.MergeTargetRes)
				})
				fieldCol(st.T("统一帧率 FPS (filter_complex)", "Target FPS"), func() {
					ui.TextInput(st.MergeTargetFPS)
				})
			})

			pathPickerRow(st, st.T("片头视频（可选，自动置顶）", "Intro Video (optional)"), st.MergeIntroPath, false)
			pathPickerRow(st, st.T("片尾视频（可选，自动置底）", "Outro Video (optional)"), st.MergeOutroPath, false)

			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.PrimaryButton(st.T("加入合并任务队列", "Enqueue Merge Task")).OnClick(func() {
					files := st.MergeFiles.Get()
					if len(files) < 2 && strings.TrimSpace(st.MergeIntroPath.Get()) == "" && strings.TrimSpace(st.MergeOutroPath.Get()) == "" {
						st.ToastMsg.Set(st.T("请至少添加 2 个视频文件", "Please add at least 2 video files"))
						return
					}
					cfg := buildMergeConfig(st)
					primary := ""
					if len(files) > 0 {
						primary = files[0]
					} else if strings.TrimSpace(st.MergeIntroPath.Get()) != "" {
						primary = strings.TrimSpace(st.MergeIntroPath.Get())
					}
					st.EnqueueSpecialTask(primary, cfg, "ffmpeg", st.T("已添加多视频合并任务到队列", "Merge task enqueued"))
				})
			})
		})

		// Live Preview with Copy
		ui.Dynamic(func() {
			cfg := buildMergeConfig(st)
			sample := "clip1.mp4"
			if len(cfg.Merge.FileList) > 0 {
				sample = cfg.Merge.FileList[0]
			} else {
				cfg.Merge.FileList = []string{"clip1.mp4", "clip2.mp4"}
			}
			res, err := ffmpeg.BuildCommandWithDuration("ffmpeg", sample, "", cfg, 0, true)
			cmdText, errMsg := "", ""
			if err != nil {
				errMsg = err.Error()
			} else {
				cmdText = res.Command
			}
			commandPreviewCard(st, st.T("实时合并命令预览", "Live Merge Command Preview"), cmdText, errMsg, "")
		})
	})
}

func buildMergeConfig(st *AppState) model.TaskConfig {
	cfg := st.CurrentConfig()
	fps, _ := strconv.Atoi(strings.TrimSpace(st.MergeTargetFPS.Get()))
	cfg.Merge = &model.MergeConfig{
		MergeMode:        strings.TrimSpace(st.MergeMode.Get()),
		TargetResolution: strings.TrimSpace(st.MergeTargetRes.Get()),
		TargetFPS:        fps,
		FileList:         append([]string(nil), st.MergeFiles.Get()...),
		IntroPath:        strings.TrimSpace(st.MergeIntroPath.Get()),
		OutroPath:        strings.TrimSpace(st.MergeOutroPath.Get()),
	}
	return cfg
}
