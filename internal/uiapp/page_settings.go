package uiapp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderSettingsPage(st *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		pageHeader(
			st.T("设置", "Settings"),
			st.T("配置外部音视频工具路径、并发执行策略、界面外观与系统桌面集成。", "Configure binary paths, worker concurrency, appearance, and native desktop integrations."),
		)

		// Binary environment & Doctor card
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(st.T("外部工具路径与环境检测", "External Binaries & Environment")).Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Button(st.T("重新检测", "Re-check")).OnClick(func() {
					st.RefreshDoctor()
					st.Notify(st.T("已完成环境重新检测", "Environment check refreshed"))
				})
			})
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(10),
				s.Radius(8),
				s.Background(colCodeBg),
			).Children(func() {
				ui.Text(st.DoctorSummary).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
			})

			pathPickerRow(st, st.T("FFmpeg 路径（留空自动检测）", "FFmpeg Path (blank = auto)"), st.FFmpegPath, false)
			pathPickerRow(st, st.T("FFprobe 路径（留空自动检测）", "FFprobe Path (blank = auto)"), st.FFprobePath, false)
			pathPickerRow(st, st.T("Auto-Editor 路径（可选）", "Auto-Editor Path (optional)"), st.AutoEditorPath, false)
		})

		// Output, concurrency, theme, language, native enhancements
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(st.T("输出与界面偏好", "Output & Preferences")).Style(s.FontSize(15), s.FontWeight(s.Semibold))

			pathPickerRow(st, st.T("默认输出目录（留空输出到源文件同目录）", "Default Output Directory"), st.DefaultOutputDir, true)

			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				fieldCol(st.T("最大并发任务数 (1-8)", "Max Workers (1-8)"), func() {
					ui.TextInput(st.MaxWorkersText)
				})
				fieldCol(st.T("主题外观", "Theme"), func() {
					ui.Dynamic(func() {
						cur := st.Theme.Get()
						opts := []struct {
							id    string
							label string
						}{
							{"system", st.T("跟随系统", "System")},
							{"light", st.T("浅色", "Light")},
							{"dark", st.T("深色", "Dark")},
						}
						ui.Row().Style(s.Gap(6)).Children(func() {
							for _, o := range opts {
								oo := o
								bg := colNeutralBg
								fg := colNeutralText
								if cur == oo.id {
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
									st.ApplyTheme(oo.id)
								}).Children(func() {
									ui.Text(oo.label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(fg))
								})
							}
						})
					})
				})
				fieldCol(st.T("界面语言", "Language"), func() {
					ui.Dynamic(func() {
						cur := st.Language.Get()
						opts := []struct {
							id    string
							label string
						}{
							{"zh-CN", "中文"},
							{"en-US", "English"},
						}
						ui.Row().Style(s.Gap(6)).Children(func() {
							for _, o := range opts {
								oo := o
								bg := colNeutralBg
								fg := colNeutralText
								if cur == oo.id {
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
									st.Language.Set(oo.id)
								}).Children(func() {
									ui.Text(oo.label).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(fg))
								})
							}
						})
					})
				})
			})

			ui.Divider()

			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Switch(st.KeepAwakeEnabled, st.T("压制任务运行时防止系统休眠 (Power.KeepAwake)", "Keep system awake during encoding (Power.KeepAwake)"))
				ui.Switch(st.NotifyOnDone, st.T("队列全部完成时发送原生系统通知", "Send native notification when queue finishes"))
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.PrimaryButton(st.T("保存设置", "Save Settings")).OnClick(func() {
					_ = st.SaveSettings()
				})
			})
		})

		// Runtime Diagnostics & pprof export card
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(st.T("运行诊断与性能快照 (pprof)", "Runtime Diagnostics & pprof")).Style(s.Grow(1), s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Button(st.T("刷新指标", "Refresh")).OnClick(func() {
					st.RefreshDiagnostics()
				})
			})
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(10),
				s.Radius(8),
				s.Background(colCodeBg),
			).Children(func() {
				ui.Text(st.DiagSummary).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Button(st.T("导出 Heap 内存快照 (.pprof)", "Export Heap Profile")).OnClick(func() {
					st.ExportHeapProfile()
				})
				ui.Button(st.T("导出 Goroutine 堆栈 (.txt)", "Export Goroutine Dump")).OnClick(func() {
					st.ExportGoroutineProfile()
				})
				ui.Dynamic(func() {
					p := st.LastProfilePath.Get()
					if p != "" {
						ui.Button(st.T("定位上次快照", "Reveal Last")).OnClick(func() {
							st.RevealOutputFile(p)
						})
					}
				})
			})
		})
	})
}

func pathPickerRow(st *AppState, label string, sig *ui.Signal[string], directory bool) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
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
