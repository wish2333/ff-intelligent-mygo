package uiapp

import (
	"fmt"
	"slices"
	"strings"

	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/preset"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type queueRowItem struct {
	Task     *model.Task
	Index    int
	Total    int
	Selected bool
	Rev      int
}

func renderQueuePage(st *AppState) {
	// Cmd+F / Ctrl+F opens FindBar when the task log drawer is open
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		if st.LogTaskID.Peek() != "" {
			st.LogFindOpen.Set(true)
		}
	})

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(14)).Children(func() {
		// Page Header + Quick Actions Toolbar
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				pageHeader(
					st.T("任务队列", "Task Queue"),
					st.T("虚拟滚动大队列 + 拖拽重排、拖放导入、多选批处理、断点暂停与可搜索完整日志。", "Virtualized queue with drag-to-reorder, native file drop, batch actions, pause/resume, and searchable logs."),
				)
			})
			ui.PrimaryButton(st.T("添加文件", "Add Files")).OnClick(func() {
				st.PickFiles(st.T("选择音视频文件", "Select Media Files"), true, func(files []string) {
					st.AddFiles(files)
				})
			})
			ui.Button(st.T("全部开始", "Start All")).OnClick(func() {
				n := st.Manager.StartAllPending(st.CurrentConfig())
				st.Notify(fmt.Sprintf(st.T("已启动 %d 个等待任务", "Started %d pending tasks"), n))
			})
			ui.Button(st.T("全部停止", "Stop All")).OnClick(func() {
				st.Manager.StopAll()
				st.Notify(st.T("已停止所有运行中任务", "Stopped all running tasks"))
			})
			ui.Button(st.T("清理已完成", "Clear Done")).OnClick(func() {
				n := st.Manager.ClearCompleted()
				st.Notify(fmt.Sprintf(st.T("已清理 %d 个终态任务", "Cleared %d finished tasks"), n))
			})
		})

		// Preset Quick-Bar + Filter & Search Strip
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(st.T("快速预设", "Preset")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
				ui.Dynamic(func() {
					_ = st.PresetRevision.Get()
					presets, _ := preset.List()
					ui.Box().Style(s.Width(260)).Children(func() {
						GroupedCombo(st.SelectedPreset, presetComboGroups(st, presets), GroupedComboOptions{
							Placeholder: st.T("选择或搜索预设…", "Select or search preset..."),
							OnSelect: func(id string) {
								st.ApplyPreset(id)
							},
						})
					})
				})
				ui.Button(st.T("应用预设", "Apply")).OnClick(func() {
					st.ApplyPreset(st.SelectedPreset.Get())
				})
				ui.Spacer()
				ui.TextInput(st.QueueSearch).Placeholder(st.T("搜索文件名…", "Search filename...")).Style(s.Width(220))
			})

			// Status Filter Pills + Multi-Select Batch Action Strip
			ui.Dynamic(func() {
				_ = st.Revision.Get()
				active := st.QueueFilter.Get()
				sum := st.Queue.Summary()
				selCount := len(st.SelectedTaskIDs.Get())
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

					ui.Spacer()

					if selCount > 0 {
						ui.Text(fmt.Sprintf(st.T("已选 %d 项", "%d selected"), selCount)).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
						ui.PrimaryButton(st.T("启动选中", "Start Sel")).OnClick(func() {
							st.BatchStartSelected()
						})
						ui.Button(st.T("套用配置", "Apply Cfg")).OnClick(func() {
							st.BatchApplyConfigSelected()
						})
						ui.Button(st.T("批量移除", "Remove Sel")).OnClick(func() {
							st.BatchRemoveSelected()
						})
						ui.Button(st.T("取消选择", "Clear")).OnClick(func() {
							st.ClearTaskSelection()
						})
					} else if sum.Total > 0 {
						ui.Button(st.T("全选任务", "Select All")).OnClick(func() {
							var ids []string
							for _, t := range st.Queue.List() {
								ids = append(ids, t.ID)
							}
							st.SelectedTaskIDs.Set(ids)
						})
					}
				})
			})
		})

		// Native Drop Zone + Virtualized Reorderable Task List (fills remaining viewport height)
		ui.Column().
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8)).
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
				// Compact drop hint bar when drag is hovering over a non-empty queue
				ui.Dynamic(func() {
					_ = st.Revision.Get()
					if st.DragHover.Get() && len(st.Queue.List()) > 0 {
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
				})

				visibleItems := ui.NewMemoFunc(func() []queueRowItem {
					rev := st.Revision.Get()
					_ = st.SelectedTaskIDs.Get()
					filter := st.QueueFilter.Get()
					query := strings.ToLower(strings.TrimSpace(st.QueueSearch.Get()))
					allTasks := st.Queue.List()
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
					out := make([]queueRowItem, len(visible))
					for i, t := range visible {
						out[i] = queueRowItem{
							Task:     t,
							Index:    i,
							Total:    len(visible),
							Selected: st.IsTaskSelected(t.ID),
							Rev:      rev,
						}
					}
					return out
				}, slices.Equal[[]queueRowItem])

				ui.Dynamic(func() {
					_ = st.Revision.Get()
					over := st.DragHover.Get()
					allTasks := st.Queue.List()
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

					if len(visibleItems.Get()) == 0 {
						ui.Column().Style(cardStyle()).Children(func() {
							ui.Text(st.T("当前筛选条件下暂无匹配任务。", "No tasks match the current filter.")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
						return
					}

					ui.List(visibleItems, func(it queueRowItem) string { return it.Task.ID }, func(it queueRowItem, _ ui.ListRow) {
						renderTaskRow(st, it.Task, it.Index, it.Total, it.Selected)
					}).
						EstimatedRowHeight(104).
						Reorder(func(rows []int, to int) {
							cur := visibleItems.Peek()
							ids := make([]string, len(cur))
							for i, it := range cur {
								ids[i] = it.Task.ID
							}
							moved := ui.MoveItems(ids, rows, to)
							if st.Queue.ReorderByIDs(moved) {
								st.Bump()
							}
						}).
						RowStyle(s.PaddingBottom(10)).
						Label(st.T("任务队列列表（支持拖拽重排）", "Task Queue List (drag to reorder)")).
						Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
				})
			})

		// Searchable Full Task Log Drawer (FindBar + TextHighlight)
		ui.Dynamic(func() {
			logID := st.LogTaskID.Get()
			if logID == "" {
				return
			}
			hl := &ui.TextHighlight{
				Terms: func() []string {
					q := strings.TrimSpace(st.LogFindQuery.Get())
					if q == "" {
						return nil
					}
					return []string{q}
				},
				Current: func() int { return st.LogFindMatch.Get() },
			}

			ui.Column().Style(cardStyle()).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						_ = st.Revision.Get()
						name := logID
						if t, ok := st.Queue.Get(logID); ok {
							name = t.FileName
						}
						ui.Text(fmt.Sprintf(st.T("任务日志 · %s", "Task Log · %s"), name)).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
					})
					ui.Button(st.T("搜索日志", "Find")).OnClick(func() {
						st.LogFindOpen.Update(func(v bool) bool { return !v })
					})
					ui.Button(st.T("复制日志", "Copy Log")).OnClick(func() {
						if t, ok := st.Queue.Get(logID); ok {
							st.CopyText(strings.Join(t.LogLines, "\n"), st.T("已复制任务日志", "Task log copied"))
						}
					})
					ui.Button(st.T("关闭日志", "Close")).OnClick(func() {
						st.LogFindOpen.Set(false)
						st.LogTaskID.Set("")
					})
				})

				ui.FindBar(st.LogFindOpen, st.LogFindQuery, hl.Count, st.LogFindMatch)

				ui.ScrollView().Style(
					s.Width(s.Fill),
					s.Height(200),
					s.Padding(12),
					s.Radius(8),
					s.BorderWidth(1),
					s.BorderStyle(s.Solid),
					s.BorderColor(s.Palette.Border),
					s.Background(colCodeBg),
				).Children(func() {
					ui.Dynamic(func() {
						_ = st.Revision.Get()
						_ = st.LogRevision.Get()
						task, ok := st.Queue.Get(logID)
						if !ok {
							return
						}
						lines := task.LogLines
						if len(lines) > 2000 {
							lines = lines[len(lines)-2000:]
						}
						logBody := strings.Join(lines, "\n")
						if logBody == "" {
							logBody = st.T("暂无日志输出", "No log output yet")
						}
						ui.Text(logBody).HighlightText(hl).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
					})
				})
			})
		})
	})
}

func renderTaskRow(st *AppState, task *model.Task, idx, total int, selected bool) {
	cardBorder := s.Palette.Border
	if selected {
		cardBorder = s.Palette.Accent
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(16),
		s.Gap(12),
		s.Radius(12),
		s.BorderWidth(1),
		s.BorderStyle(s.Solid),
		s.BorderColor(cardBorder),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			// Multi-select toggle pill
			checkBg := colNeutralBg
			checkFg := colNeutralText
			checkMark := "☐"
			if selected {
				checkBg = s.Palette.Selection
				checkFg = s.Palette.Accent
				checkMark = "☑"
			}
			ui.ButtonBase().Style(
				s.PaddingX(6),
				s.PaddingY(3),
				s.Radius(6),
				s.Cursor(s.CursorPointer),
				s.Background(checkBg),
			).OnClick(func() {
				st.ToggleTaskSelected(task.ID)
			}).Children(func() {
				ui.Text(checkMark).Style(s.FontSize(13), s.TextColor(checkFg))
			})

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
					if task.HasCustomConfig {
						ui.Box().Style(s.PaddingX(6), s.PaddingY(1), s.Radius(999), s.Background(s.Palette.Selection)).Children(func() {
							ui.Text(st.T("独立配置", "Custom Config")).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
						})
					} else if task.HasCustomClip && task.Config.Clip != nil {
						ui.Box().Style(s.PaddingX(6), s.PaddingY(1), s.Radius(999), s.Background(s.Palette.Selection)).Children(func() {
							ui.Text(st.T("独立裁剪", "Custom Clip")).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
						})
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

			// Quick Floating Preview, Per-Task Config & Inspect actions
			if task.FilePath != "" {
				ui.Button(st.T("预览", "Preview")).OnClick(func() {
					st.OpenPreviewModal(task.FilePath, task.ID)
				})
				if task.State == model.StatePending {
					ui.Button(st.T("配置", "Config")).OnClick(func() {
						st.EditTaskConfig(task.ID)
					})
				}
				ui.Button(st.T("探测", "Inspect")).OnClick(func() {
					st.Page.Set("custom")
					st.InspectFile(task.FilePath)
				})
			}

			// State-machine mapped actions
			switch task.State {
			case model.StatePending:
				if idx > 0 {
					ui.Button("↑").OnClick(func() {
						if st.Queue.MoveTask(task.ID, -1) {
							st.Bump()
						}
					})
				}
				if idx < total-1 {
					ui.Button("↓").OnClick(func() {
						if st.Queue.MoveTask(task.ID, 1) {
							st.Bump()
						}
					})
				}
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
				ui.Button(st.T("日志", "Log")).OnClick(func() {
					st.LogTaskID.Set(task.ID)
				})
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

		// Running / Paused live progress bar isolated to per-task signal (no full-queue rebuild on progress ticks)
		if task.State == model.StateRunning || task.State == model.StatePaused {
			progSig := st.TaskProgressSignal(task.ID, task.Progress)
			ui.Dynamic(func() {
				p := progSig.Get()
				frac := p.Percent / 100.0
				if frac < 0 {
					frac = 0
				}
				if frac > 1 {
					frac = 1
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.ProgressBar(frac).Style(s.Grow(1))
					info := fmt.Sprintf("%.1f%%", p.Percent)
					if p.TotalSeconds > 0 {
						info += fmt.Sprintf(" (%s/%s)", formatShortTime(p.CurrentSeconds), formatShortTime(p.TotalSeconds))
					}
					if p.Speed != "" {
						info += " · " + strings.TrimSuffix(p.Speed, "x") + "x"
					}
					if p.FPS != "" {
						info += " · " + p.FPS + "fps"
					}
					if p.EstimatedRemaining != "" {
						info += st.T(" · 剩余 ", " · ETA ") + p.EstimatedRemaining
					}
					ui.Text(info).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
			})
		}

		// Completed output size + compression ratio summary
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

func formatShortTime(sec float64) string {
	total := int(sec + 0.5)
	if total < 0 {
		total = 0
	}
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
