package uiapp

import (
	"fmt"
	"strings"

	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/preset"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderQueuePage(st *AppState) {
	presets, _ := preset.List()
	presetIDs := make([]string, 0, len(presets))
	presetNames := make(map[string]string, len(presets))
	for _, p := range presets {
		presetIDs = append(presetIDs, p.ID)
		presetNames[p.ID] = p.Name
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		// Page Header + Quick Actions Toolbar
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				pageHeader(
					st.T("任务队列", "Task Queue"),
					st.T("批量管理转码、混流、合并与自动剪辑任务，支持原生拖放与断点暂停。", "Manage batch transcode, mux, merge, and auto-cut tasks with native drop and pause/resume."),
				)
			})
			ui.PrimaryButton(st.T("添加文件", "Add Files")).OnClick(func() {
				st.PickFiles(st.T("选择音视频文件", "Select Media Files"), true, func(files []string) {
					st.AddFiles(files)
				})
			})
			ui.Button(st.T("全部开始", "Start All")).OnClick(func() {
				n := st.Manager.StartAllPending(st.CurrentConfig())
				st.ToastMsg.Set(fmt.Sprintf(st.T("已启动 %d 个等待任务", "Started %d pending tasks"), n))
			})
			ui.Button(st.T("全部停止", "Stop All")).OnClick(func() {
				st.Manager.StopAll()
				st.ToastMsg.Set(st.T("已停止所有运行中任务", "Stopped all running tasks"))
			})
			ui.Button(st.T("清理已完成", "Clear Done")).OnClick(func() {
				n := st.Manager.ClearCompleted()
				st.ToastMsg.Set(fmt.Sprintf(st.T("已清理 %d 个终态任务", "Cleared %d finished tasks"), n))
			})
		})

		// Preset Quick-Bar + Filter & Search Strip
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(st.T("快速预设", "Preset")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
				ui.SelectNamed(st.SelectedPreset, presetIDs, func(id string) string {
					if name, ok := presetNames[id]; ok {
						return name
					}
					return id
				})
				ui.Button(st.T("应用预设", "Apply")).OnClick(func() {
					st.ApplyPreset(st.SelectedPreset.Get())
				})
				ui.Spacer()
				ui.TextInput(st.QueueSearch).Style(s.Width(220))
			})

			// Status Filter Pills
			ui.Dynamic(func() {
				_ = st.Revision.Get()
				active := st.QueueFilter.Get()
				sum := st.Queue.Summary()
				filters := []struct {
					id    string
					label string
				}{
					{"all", fmt.Sprintf(st.T("全部 %d", "All %d"), sum.Total)},
					{"pending", fmt.Sprintf(st.T("等待 %d", "Pending %d"), sum.Pending)},
					{"running", fmt.Sprintf(st.T("运行中 %d", "Running %d"), sum.Running+sum.Paused)},
					{"completed", fmt.Sprintf(st.T("已完成 %d", "Done %d"), sum.Completed)},
					{"failed", fmt.Sprintf(st.T("失败 %d", "Failed %d"), sum.Failed)},
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
					for _, f := range filters {
						ff := f
						isAct := active == ff.id
						bg := colNeutralBg
						fg := colNeutralText
						if isAct {
							bg = s.Palette.Selection
							fg = s.Palette.Accent
						}
						ui.ButtonBase().Style(
							s.PaddingX(10),
							s.PaddingY(4),
							s.Radius(999),
							s.Cursor(s.CursorPointer),
							s.Background(bg),
						).OnClick(func() {
							st.QueueFilter.Set(ff.id)
						}).Children(func() {
							ui.Text(ff.label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(fg))
						})
					}
				})
			})
		})

		// Native Drop Zone + Task List
		ui.Box().
			Style(s.Width(s.Fill)).
			OnFileDragOver(func(over bool) {
				st.DragHover.Set(over)
			}).
			OnFileDrop(func(files []string) {
				st.DragHover.Set(false)
				if len(files) > 0 {
					st.AddFiles(files)
				}
			}).
			Children(func() {
				ui.Dynamic(func() {
					_ = st.Revision.Get()
					over := st.DragHover.Get()
					filter := st.QueueFilter.Get()
					query := strings.ToLower(strings.TrimSpace(st.QueueSearch.Get()))
					allTasks := st.Queue.List()

					// Empty queue teaches the workflow directly
					if len(allTasks) == 0 {
						bg := colDropBg
						borderCol := s.Palette.BorderStrong
						if over {
							bg = colDropHoverBg
							borderCol = s.Palette.Accent
						}
						ui.Column().Style(
							s.Width(s.Fill),
							s.Padding(36),
							s.Gap(10),
							s.Align(s.Center),
							s.Radius(12),
							s.BorderWidth(1),
							s.BorderStyle(s.Dashed),
							s.BorderColor(borderCol),
							s.Background(bg),
						).Children(func() {
							ui.Icon(icoUpload).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.Accent))
							title := st.T("将音视频文件拖放到此处，或点击下方按钮导入", "Drop media files here, or choose files below")
							if over {
								title = st.T("松开鼠标以添加到任务队列", "Release to enqueue media files")
							}
							ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
							ui.Text("MP4 · MOV · MKV · WebM · MP3 · WAV · FLAC").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							ui.Box().Style(s.Height(4))
							ui.PrimaryButton(st.T("选择音视频文件", "Choose Media Files")).OnClick(func() {
								st.PickFiles(st.T("选择音视频文件", "Select Media Files"), true, func(files []string) {
									st.AddFiles(files)
								})
							})
						})
						return
					}

					// Filter tasks
					var visible []*model.Task
					for _, t := range allTasks {
						if filter == "pending" && t.State != model.StatePending {
							continue
						}
						if filter == "running" && t.State != model.StateRunning && t.State != model.StatePaused {
							continue
						}
						if filter == "completed" && t.State != model.StateCompleted {
							continue
						}
						if filter == "failed" && t.State != model.StateFailed {
							continue
						}
						if query != "" && !strings.Contains(strings.ToLower(t.FileName), query) && !strings.Contains(strings.ToLower(t.FilePath), query) {
							continue
						}
						visible = append(visible, t)
					}

					ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						// Compact drop hint bar when drag is hovering over a non-empty queue
						if over {
							ui.Box().Style(
								s.Width(s.Fill),
								s.Padding(12),
								s.Radius(10),
								s.BorderWidth(1),
								s.BorderStyle(s.Dashed),
								s.BorderColor(s.Palette.Accent),
								s.Background(colDropHoverBg),
							).Children(func() {
								ui.Text(st.T("松开鼠标以将拖入文件追加到队列", "Release to append dropped files to queue")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colInfoText))
							})
						}

						if len(visible) == 0 {
							ui.Column().Style(cardStyle()).Children(func() {
								ui.Text(st.T("当前筛选条件下暂无匹配任务。", "No tasks match the current filter.")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							})
							return
						}

						for _, t := range visible {
							task := t
							renderTaskRow(st, task)
						}
					})
				})
			})

		// Inline Task Log Panel
		ui.Dynamic(func() {
			_ = st.Revision.Get()
			logID := st.LogTaskID.Get()
			if logID == "" {
				return
			}
			task, ok := st.Queue.Get(logID)
			if !ok {
				return
			}
			lines := task.LogLines
			if len(lines) > 24 {
				lines = lines[len(lines)-24:]
			}
			logBody := strings.Join(lines, "\n")
			if logBody == "" {
				logBody = st.T("暂无日志输出", "No log output yet")
			}

			ui.Column().Style(cardStyle()).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(fmt.Sprintf(st.T("任务日志 · %s", "Task Log · %s"), task.FileName)).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
					ui.Button(st.T("复制日志", "Copy Log")).OnClick(func() {
						st.CopyText(logBody, st.T("已复制任务日志", "Task log copied"))
					})
					ui.Button(st.T("关闭日志", "Close")).OnClick(func() {
						st.LogTaskID.Set("")
					})
				})
				ui.Box().Style(
					s.Width(s.Fill),
					s.Padding(12),
					s.Radius(8),
					s.BorderWidth(1),
					s.BorderStyle(s.Solid),
					s.BorderColor(s.Palette.Border),
					s.Background(colCodeBg),
				).Children(func() {
					ui.Text(logBody).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
				})
			})
		})
	})
}

func renderTaskRow(st *AppState, task *model.Task) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(task.FileName).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					if task.TaskType == "auto_editor" {
						ui.Badge("Auto-Editor")
					} else if task.Config.Merge != nil {
						ui.Badge(st.T("合并", "Merge"))
					} else if task.Config.AvsMix != nil {
						ui.Badge(st.T("混流", "AvsMix"))
					} else if task.Config.CustomCommand != nil {
						ui.Badge(st.T("自定义", "Custom"))
					}
				})

				var metaParts []string
				metaParts = append(metaParts, task.FilePath)
				if task.FileSizeBytes > 0 {
					metaParts = append(metaParts, formatBytes(task.FileSizeBytes))
				}
				if task.DurationSeconds > 0 {
					metaParts = append(metaParts, fmt.Sprintf("%.1fs", task.DurationSeconds))
				}
				ui.Text(strings.Join(metaParts, "  ·  ")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})

			statePill(st, task.State)

			// State-machine mapped actions
			switch task.State {
			case model.StatePending:
				ui.PrimaryButton(st.T("开始", "Start")).OnClick(func() {
					_ = st.Manager.StartTask(task.ID, st.CurrentConfig())
				})
				ui.Button(st.T("移除", "Remove")).OnClick(func() {
					_ = st.Queue.Remove(task.ID)
					st.Bump()
				})
			case model.StateRunning:
				ui.Button(st.T("暂停", "Pause")).OnClick(func() {
					_ = st.Manager.PauseTask(task.ID)
				})
				ui.Button(st.T("停止", "Stop")).OnClick(func() {
					_ = st.Manager.StopTask(task.ID)
				})
				ui.Button(st.T("日志", "Log")).OnClick(func() {
					st.LogTaskID.Set(task.ID)
				})
			case model.StatePaused:
				ui.PrimaryButton(st.T("恢复", "Resume")).OnClick(func() {
					_ = st.Manager.ResumeTask(task.ID)
				})
				ui.Button(st.T("停止", "Stop")).OnClick(func() {
					_ = st.Manager.StopTask(task.ID)
				})
				ui.Button(st.T("日志", "Log")).OnClick(func() {
					st.LogTaskID.Set(task.ID)
				})
			case model.StateFailed:
				ui.PrimaryButton(st.T("重试", "Retry")).OnClick(func() {
					_ = st.Manager.RetryTask(task.ID)
				})
				ui.Button(st.T("日志", "Log")).OnClick(func() {
					st.LogTaskID.Set(task.ID)
				})
				ui.Button(st.T("移除", "Remove")).OnClick(func() {
					_ = st.Queue.Remove(task.ID)
					st.Bump()
				})
			case model.StateCompleted:
				if task.OutputPath != "" {
					ui.Button(st.T("打开", "Open")).OnClick(func() {
						st.OpenOutputFile(task.OutputPath)
					})
					ui.Button(st.T("定位文件", "Reveal")).OnClick(func() {
						st.RevealOutputFile(task.OutputPath)
					})
				}
				ui.Button(st.T("重置", "Reset")).OnClick(func() {
					_ = st.Manager.ResetTask(task.ID)
				})
				ui.Button(st.T("移除", "Remove")).OnClick(func() {
					_ = st.Queue.Remove(task.ID)
					st.Bump()
				})
			case model.StateCancelled:
				ui.Button(st.T("重置", "Reset")).OnClick(func() {
					_ = st.Manager.ResetTask(task.ID)
				})
				ui.Button(st.T("移除", "Remove")).OnClick(func() {
					_ = st.Queue.Remove(task.ID)
					st.Bump()
				})
			}
		})

		// Failed inline error callout
		if task.State == model.StateFailed && task.Error != "" {
			ui.Box().Style(
				s.Width(s.Fill),
				s.PaddingX(10),
				s.PaddingY(6),
				s.Radius(8),
				s.Background(colDangerBg),
			).Children(func() {
				ui.Text(task.Error).Style(s.FontSize(11), s.TextColor(colDangerText))
			})
		}

		// Running / Paused live progress bar
		if task.State == model.StateRunning || task.State == model.StatePaused {
			frac := task.Progress.Percent / 100.0
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.ProgressBar(frac).Style(s.Grow(1))
				info := fmt.Sprintf("%.1f%%", task.Progress.Percent)
				if task.Progress.Speed != "" {
					info += " · " + strings.TrimSuffix(task.Progress.Speed, "x") + "x"
				}
				if task.Progress.FPS != "" {
					info += " · " + task.Progress.FPS + "fps"
				}
				ui.Text(info).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		}

		// Completed output size + compression ratio summary (matching v2.2.6 UX improvement)
		if task.State == model.StateCompleted {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				if task.OutputFileSizeBytes > 0 {
					ratioText := formatBytes(task.OutputFileSizeBytes)
					ratioCol := colSuccessText
					if task.FileSizeBytes > 0 {
						deltaPct := (float64(task.OutputFileSizeBytes) - float64(task.FileSizeBytes)) / float64(task.FileSizeBytes) * 100
						ratioText = fmt.Sprintf("%s (%+.1f%%)", formatBytes(task.OutputFileSizeBytes), deltaPct)
						if deltaPct > 0 {
							ratioCol = colWarnText
						}
					}
					ui.Text(ratioText).Style(s.Font("monospace"), s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(ratioCol))
				}
				if task.OutputPath != "" {
					ui.Text(task.OutputPath).Style(s.Grow(1), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
}
