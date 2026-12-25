package uiapp

import (
	"encoding/json"
	"strings"

	"ff-intelligent-mygo/internal/autoeditor"
	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderAutoCutPage(st *AppState) {
	cardStyle := s.Of(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(10),
		s.Background(s.Palette.Surface),
	)

	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Column().Style(cardStyle).Children(func() {
			ui.Text(st.T("智能自动剪辑 (Auto-Editor)", "Smart Auto-Cut (Auto-Editor)")).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Text(st.T("自动识别并裁剪口播视频中的静音片段或静止画面，支持队列并发执行与实时进度条。", "Automatically cut silent or static segments with queued execution and live progress.")).Style(s.FontSize(12))

			pathPickerRow(st, st.T("输入音视频文件 (.mp4/.mov/.mkv/.mp3/.wav)", "Input Media File"), st.ACInputPath, false)

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("检测方式", "Edit Method"), func() {
					ui.SelectNamed(st.ACEditMethod, []string{"audio", "motion", "subtitle"}, func(v string) string {
						switch v {
						case "motion":
							return st.T("画面运动 (motion)", "Motion")
						case "subtitle":
							return st.T("字幕时间轴 (subtitle)", "Subtitle")
						default:
							return st.T("音频音量 (audio)", "Audio")
						}
					})
				})
				fieldCol(st.T("静音/运动阈值 (如 0.04)", "Threshold (e.g. 0.04)"), func() {
					ui.TextInput(st.ACThreshold)
				})
				fieldCol(st.T("保留边距 Margin (如 0.2s)", "Margin (e.g. 0.2s)"), func() {
					ui.TextInput(st.ACMargin)
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("静音片段处理 (--when-silent)", "When Silent"), func() {
					ui.Select(st.ACWhenSilent, []string{"cut", "speed:4", "speed:8", "nil"})
				})
				fieldCol(st.T("正常片段处理 (--when-normal)", "When Normal"), func() {
					ui.Select(st.ACWhenNormal, []string{"nil", "speed:1.25", "speed:1.5", "cut"})
				})
				fieldCol(st.T("CRF 质量（留空默认）", "CRF (blank = default)"), func() {
					ui.TextInput(st.ACCRF)
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("视频编码器（留空默认）", "Video Codec"), func() {
					ui.TextInput(st.ACVideoCodec)
				})
				fieldCol(st.T("音频编码器（留空默认）", "Audio Codec"), func() {
					ui.TextInput(st.ACAudioCodec)
				})
				fieldCol(st.T("目标分辨率（如 1920,1080）", "Resolution"), func() {
					ui.TextInput(st.ACResolution)
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				ui.Checkbox(st.ACFaststart, st.T("启用 MP4 Faststart（推荐）", "Enable MP4 Faststart"))
				ui.Checkbox(st.ACNoCache, st.T("禁用分析缓存 (--no-cache)", "Disable cache (--no-cache)"))
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.PrimaryButton(st.T("加入自动剪辑队列", "Enqueue Auto-Cut Task")).OnClick(func() {
					inPath := strings.TrimSpace(st.ACInputPath.Get())
					if inPath == "" {
						st.ToastMsg.Set(st.T("请先选择输入音视频文件", "Please select an input media file first"))
						return
					}
					params := st.CurrentAutoEditorParams()
					var paramMap map[string]any
					if raw, err := json.Marshal(params); err == nil {
						_ = json.Unmarshal(raw, &paramMap)
					}
					cfg := model.DefaultTaskConfig()
					cfg.OutputDir = strings.TrimSpace(st.DefaultOutputDir.Get())
					cfg.AutoEditorParams = paramMap
					st.EnqueueSpecialTask(inPath, cfg, "auto_editor", st.T("已添加自动剪辑任务到队列", "Auto-Cut task enqueued"))
				})
			})
		})

		// Live Auto-Editor Command Preview
		ui.Column().Style(cardStyle).Children(func() {
			ui.Text(st.T("实时 Auto-Editor 命令预览", "Live Auto-Editor Command Preview")).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Dynamic(func() {
				params := st.CurrentAutoEditorParams()
				params.PreviewMode = true
				sample := strings.TrimSpace(st.ACInputPath.Get())
				if sample == "" {
					sample = "input.mp4"
				}
				argv := autoeditor.BuildCommand(sample, params, "auto-editor", "")
				ui.Text(strings.Join(argv, " ")).Style(s.FontSize(11))
			})
		})
	})
}
