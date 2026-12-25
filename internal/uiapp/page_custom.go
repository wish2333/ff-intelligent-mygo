package uiapp

import (
	"strings"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderCustomCommandPage(st *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(
			st.T("自定义 FFmpeg 参数", "Custom FFmpeg Command"),
			st.T("自动拆分输入侧参数（如 -ss/-hwaccel）与输出侧参数，无需手写 -i 与输出路径。", "Input-side flags (-ss/-hwaccel) and output flags are split automatically; omit -i and output path."),
		)

		ui.Column().Style(cardStyle()).Children(func() {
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
