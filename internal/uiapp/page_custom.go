package uiapp

import (
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderCustomCommandPage(st *AppState) {
	cardStyle := s.Of(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(10),
		s.Background(s.Palette.Surface),
	)

	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Column().Style(cardStyle).Children(func() {
			ui.Text(st.T("自定义 FFmpeg 参数", "Custom FFmpeg Command")).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Text(st.T("支持输入侧参数（如 -ss/-hwaccel）与输出侧参数自动拆分，无需手动写 -i 和输出路径。", "Input-side flags (e.g. -ss/-hwaccel) and output flags are split automatically; omit -i and output path.")).Style(s.FontSize(12))

			pathPickerRow(st, st.T("输入文件", "Input File"), st.CustomInputPath, false)

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("原始 FFmpeg 参数", "Raw FFmpeg Arguments"), func() {
					ui.TextInput(st.CustomRawArgs)
				})
				fieldCol(st.T("输出扩展名", "Output Extension"), func() {
					ui.Select(st.CustomOutputExt, []string{".mp4", ".mkv", ".mov", ".webm", ".mp3", ".flac", ".wav", ".gif"})
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.PrimaryButton(st.T("加入自定义命令队列", "Enqueue Custom Task")).OnClick(func() {
					inPath := strings.TrimSpace(st.CustomInputPath.Get())
					if inPath == "" {
						st.ToastMsg.Set(st.T("请先选择输入文件", "Please select an input file first"))
						return
					}
					if strings.TrimSpace(st.CustomRawArgs.Get()) == "" {
						st.ToastMsg.Set(st.T("请输入 FFmpeg 参数", "Please enter FFmpeg arguments"))
						return
					}
					cfg := buildCustomConfig(st)
					st.EnqueueSpecialTask(inPath, cfg, "ffmpeg", st.T("已添加自定义命令任务到队列", "Custom command task enqueued"))
				})
			})
		})

		// Live Preview
		ui.Column().Style(cardStyle).Children(func() {
			ui.Text(st.T("实时自定义命令预览", "Live Custom Command Preview")).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Dynamic(func() {
				cfg := buildCustomConfig(st)
				sample := strings.TrimSpace(st.CustomInputPath.Get())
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

func buildCustomConfig(st *AppState) model.TaskConfig {
	cfg := st.CurrentConfig()
	cfg.CustomCommand = &model.CustomCommandConfig{
		RawArgs:         strings.TrimSpace(st.CustomRawArgs.Get()),
		OutputExtension: strings.TrimSpace(st.CustomOutputExt.Get()),
	}
	return cfg
}
