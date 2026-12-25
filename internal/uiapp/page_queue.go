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
	cardStyle := s.Of(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(10),
		s.Background(s.Palette.Surface),
	)

	// Collect preset IDs for quick selector
	presets, _ := preset.List()
	presetIDs := make([]string, 0, len(presets))
	presetNames := make(map[string]string, len(presets))
	for _, p := range presets {
		presetIDs = append(presetIDs, p.ID)
		presetNames[p.ID] = p.Name
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		// Top toolbar: Add files, Preset quick selector, Batch controls
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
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
			ui.Button(st.T("清理已完成", "Clear Completed")).OnClick(func() {
				n := st.Manager.ClearCompleted()
				st.ToastMsg.Set(fmt.Sprintf(st.T("已清理 %d 个终态任务", "Cleared %d finished tasks"), n))
			})
			ui.Spacer()
			ui.SelectNamed(st.SelectedPreset, presetIDs, func(id string) string {
				if name, ok := presetNames[id]; ok {
					return name
				}
				return id
			})
			ui.Button(st.T("应用预设", "Apply Preset")).OnClick(func() {
				st.ApplyPreset(st.SelectedPreset.Get())
			})
		})

		// Drop Zone + Queue Summary
		ui.Box().
			Style(cardStyle).
			OnFileDragOver(func(over bool) {
				st.DragHover.Set(over)
			}).
			OnFileDrop(func(files []string) {
				st.DragHover.Set(false)
				if len(files) > 0 {
					st.AddFiles(files)
					st.ToastMsg.Set(fmt.Sprintf(st.T("已拖入 %d 个文件", "Added %d dropped files"), len(files)))
				}
			}).
			Children(func() {
				ui.Dynamic(func() {
					_ = st.Revision.Get()
					sum := st.Queue.Summary()
					over := st.DragHover.Get()
					hint := st.T("将音视频文件拖放到此处即可加入队列（原生 OnFileDrop）", "Drop media files here to enqueue (native OnFileDrop)")
					if over {
						hint = st.T("松开鼠标以添加文件到队列...", "Release to add files to queue...")
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						ui.Text(hint).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
						ui.Badge(fmt.Sprintf(st.T("总计 %d", "Total %d"), sum.Total))
						ui.Badge(fmt.Sprintf(st.T("等待 %d", "Pending %d"), sum.Pending))
						ui.Badge(fmt.Sprintf(st.T("运行 %d", "Running %d"), sum.Running))
						ui.Badge(fmt.Sprintf(st.T("完成 %d", "Done %d"), sum.Completed))
						ui.Badge(fmt.Sprintf(st.T("失败 %d", "Failed %d"), sum.Failed))
					})
				})
			})

		// Reactive Task List
		ui.Dynamic(func() {
			_ = st.Revision.Get()
			tasks := st.Queue.List()
			if len(tasks) == 0 {
				ui.Column().Style(cardStyle).Children(func() {
					ui.Text(st.T("队列为空。点击「添加文件」或直接将视频拖入窗口。", "Queue is empty. Click 'Add Files' or drop videos into the window.")).Style(s.FontSize(13))
				})
				return
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				for _, t := range tasks {
					task := t
					renderTaskRow(st, task, cardStyle)
				}
			})
		})

		// Inline Task Log Panel (when a task is selected)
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
			ui.Column().Style(cardStyle).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text(fmt.Sprintf(st.T("任务日志 · %s", "Task Log · %s"), task.FileName)).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
					ui.Button(st.T("关闭日志", "Close Log")).OnClick(func() {
						st.LogTaskID.Set("")
					})
				})
				lines := task.LogLines
				if len(lines) > 20 {
					lines = lines[len(lines)-20:]
				}
				logBody := strings.Join(lines, "\n")
				if logBody == "" {
					logBody = st.T("暂无日志输出", "No log output yet")
				}
				ui.Text(logBody).Style(s.FontSize(11))
			})
		})
	})
}

func renderTaskRow(st *AppState, task *model.Task, cardStyle s.Attr) {
	ui.Column().Style(cardStyle).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(task.FileName).Style(s.FontSize(14), s.FontWeight(s.Semibold))
				meta := task.FilePath
				if task.DurationSeconds > 0 {
					meta = fmt.Sprintf("%s · %.1fs", task.FilePath, task.DurationSeconds)
				}
				if task.Error != "" {
					meta = meta + " · ERROR: " + task.Error
				}
				ui.Text(meta).Style(s.FontSize(11))
			})

			ui.Badge(string(task.State))

			// State-machine mapped buttons matching docs/StateMachine.md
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
			case model.StateCompleted, model.StateCancelled:
				ui.Button(st.T("重置", "Reset")).OnClick(func() {
					_ = st.Manager.ResetTask(task.ID)
				})
				ui.Button(st.T("移除", "Remove")).OnClick(func() {
					_ = st.Queue.Remove(task.ID)
					st.Bump()
				})
			}
		})

		// Progress bar for running/paused/completed tasks
		if task.State == model.StateRunning || task.State == model.StatePaused || task.State == model.StateCompleted {
			frac := task.Progress.Percent / 100.0
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.ProgressBar(frac).Style(s.Grow(1))
				info := fmt.Sprintf("%.1f%%", task.Progress.Percent)
				if task.Progress.Speed != "" {
					info += " · " + task.Progress.Speed
				}
				if task.Progress.FPS != "" {
					info += " · " + task.Progress.FPS + "fps"
				}
				ui.Text(info).Style(s.FontSize(11))
			})
		}
	})
}
