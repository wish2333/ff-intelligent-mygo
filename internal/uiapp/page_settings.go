package uiapp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderSettingsPage(st *AppState) {
	cardStyle := s.Of(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(10),
		s.Background(s.Palette.Surface),
	)

	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		// Binary environment & Doctor card
		ui.Column().Style(cardStyle).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Text(st.T("外部工具路径与环境检测", "External Binaries & Environment")).Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Button(st.T("重新检测", "Re-check")).OnClick(func() {
					st.RefreshDoctor()
					st.ToastMsg.Set(st.T("已完成环境重新检测", "Environment check refreshed"))
				})
			})
			ui.Text(st.DoctorSummary).Style(s.FontSize(12))

			pathPickerRow(st, st.T("FFmpeg 路径（留空自动检测）", "FFmpeg Path (blank = auto)"), st.FFmpegPath, false)
			pathPickerRow(st, st.T("FFprobe 路径（留空自动检测）", "FFprobe Path (blank = auto)"), st.FFprobePath, false)
			pathPickerRow(st, st.T("Auto-Editor 路径（可选）", "Auto-Editor Path (optional)"), st.AutoEditorPath, false)
		})

		// Output, concurrency, theme, language, native enhancements
		ui.Column().Style(cardStyle).Children(func() {
			ui.Text(st.T("输出与界面偏好", "Output & Preferences")).Style(s.FontSize(15), s.FontWeight(s.Semibold))

			pathPickerRow(st, st.T("默认输出目录（留空输出到源文件同目录）", "Default Output Directory"), st.DefaultOutputDir, true)

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("最大并发任务数 (1-8)", "Max Workers (1-8)"), func() {
					ui.TextInput(st.MaxWorkersText)
				})
				fieldCol(st.T("主题外观", "Theme"), func() {
					ui.Row().Style(s.Gap(6)).Children(func() {
						ui.Button(st.T("跟随系统", "System")).OnClick(func() { st.ApplyTheme("system") })
						ui.Button(st.T("浅色", "Light")).OnClick(func() { st.ApplyTheme("light") })
						ui.Button(st.T("深色", "Dark")).OnClick(func() { st.ApplyTheme("dark") })
					})
				})
				fieldCol(st.T("界面语言", "Language"), func() {
					ui.Row().Style(s.Gap(6)).Children(func() {
						ui.Button("中文").OnClick(func() { st.Language.Set("zh-CN") })
						ui.Button("English").OnClick(func() { st.Language.Set("en-US") })
					})
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				ui.Checkbox(st.KeepAwakeEnabled, st.T("压制任务运行时防止系统休眠 (Power.KeepAwake)", "Keep system awake during encoding (Power.KeepAwake)"))
				ui.Checkbox(st.NotifyOnDone, st.T("队列全部完成时发送原生系统通知", "Send native notification when queue finishes"))
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.PrimaryButton(st.T("保存设置", "Save Settings")).OnClick(func() {
					_ = st.SaveSettings()
				})
			})
		})
	})
}

func pathPickerRow(st *AppState, label string, sig *ui.Signal[string], directory bool) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(label).Style(s.FontSize(12))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.TextInput(sig).Style(s.Grow(1))
			ui.Button(st.T("选择", "Browse")).OnClick(func() {
				if directory {
					st.PickDirectory(label, func(dir string) {
						sig.Set(dir)
					})
					return
				}
				st.PickFile(label, func(path string) {
					sig.Set(path)
				})
			})
		})
	})
}
