package uiapp

import (
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderAvsMixPage(st *AppState) {
	cardStyle := s.Of(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(10),
		s.Background(s.Palette.Surface),
	)

	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Column().Style(cardStyle).Children(func() {
			ui.Text(st.T("音视频混流与字幕压制", "Audio/Video Mix & Subtitles")).Style(s.FontSize(15), s.FontWeight(s.Semibold))

			pathPickerRow(st, st.T("主视频文件", "Primary Video File"), st.AvsVideoPath, false)
			pathPickerRow(st, st.T("外部音轨文件（可选，如 .mp3/.aac/.wav）", "External Audio File (optional)"), st.AvsAudioPath, false)
			pathPickerRow(st, st.T("字幕文件（可选，如 .srt/.ass/.vtt）", "Subtitle File (optional)"), st.AvsSubtitlePath, false)

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("字幕封装模式", "Subtitle Mode"), func() {
					ui.SelectNamed(st.AvsSubtitleMode, []string{"embed", "burn"}, func(v string) string {
						if v == "burn" {
							return st.T("硬字幕烧录 (burn · 自动转码)", "Hardsub Burn (re-encode)")
						}
						return st.T("软字幕封装 (embed · 无损)", "Soft Subtitle Embed")
					})
				})
				fieldCol(st.T("字幕语言代码", "Subtitle Language"), func() {
					ui.TextInput(st.AvsSubtitleLang)
				})
				fieldCol(st.T("音轨处理", "Audio Handling"), func() {
					ui.Checkbox(st.AvsReplaceAudio, st.T("替换原视频音轨", "Replace original audio"))
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.PrimaryButton(st.T("加入混流任务队列", "Enqueue AvsMix Task")).OnClick(func() {
					video := strings.TrimSpace(st.AvsVideoPath.Get())
					if video == "" {
						st.ToastMsg.Set(st.T("请先选择主视频文件", "Please select a primary video file first"))
						return
					}
					cfg := buildAvsMixConfig(st)
					st.EnqueueSpecialTask(video, cfg, "ffmpeg", st.T("已添加音视频混流任务到队列", "AvsMix task enqueued"))
				})
				ui.Button(st.T("清空表单", "Clear Form")).OnClick(func() {
					st.AvsVideoPath.Set("")
					st.AvsAudioPath.Set("")
					st.AvsSubtitlePath.Set("")
				})
			})
		})

		// Live Command Preview
		ui.Column().Style(cardStyle).Children(func() {
			ui.Text(st.T("实时混流命令预览", "Live AvsMix Command Preview")).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Dynamic(func() {
				cfg := buildAvsMixConfig(st)
				sample := strings.TrimSpace(st.AvsVideoPath.Get())
				if sample == "" {
					sample = "input.mp4"
				}
				res, err := ffmpeg.BuildCommandWithDuration("ffmpeg", sample, "", cfg, 0, true)
				if err != nil {
					ui.Text(st.T("配置校验提示: ", "Validation: ") + err.Error()).Style(s.FontSize(12))
					return
				}
				ui.Text(res.Command).Style(s.FontSize(11))
			})
		})
	})
}

func buildAvsMixConfig(st *AppState) model.TaskConfig {
	cfg := st.CurrentConfig()
	cfg.AvsMix = &model.AudioSubtitleConfig{
		ExternalAudioPath: strings.TrimSpace(st.AvsAudioPath.Get()),
		SubtitlePath:      strings.TrimSpace(st.AvsSubtitlePath.Get()),
		SubtitleMode:      strings.TrimSpace(st.AvsSubtitleMode.Get()),
		SubtitleLanguage:  strings.TrimSpace(st.AvsSubtitleLang.Get()),
		ReplaceAudio:      st.AvsReplaceAudio.Get(),
	}
	return cfg
}
