package uiapp

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

// FormatClipTimestamp formats seconds into H:mm:ss.fff (matching internal/ffmpeg clip syntax).
func FormatClipTimestamp(sec float64) string {
	if math.IsNaN(sec) || sec < 0 {
		sec = 0
	}
	msTotal := int64(math.Round(sec * 1000))
	h := msTotal / 3600000
	msTotal %= 3600000
	m := msTotal / 60000
	msTotal %= 60000
	secs := msTotal / 1000
	ms := msTotal % 1000
	return fmt.Sprintf("%d:%02d:%02d.%03d", h, m, secs, ms)
}

// ParseClipTimestamp parses H:mm:ss.fff, mm:ss.fff, or plain seconds into float64 seconds.
func ParseClipTimestamp(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	parts := strings.Split(raw, ":")
	switch len(parts) {
	case 1:
		v, err := strconv.ParseFloat(parts[0], 64)
		if err != nil || v < 0 {
			return 0, false
		}
		return v, true
	case 2:
		m, err1 := strconv.ParseFloat(parts[0], 64)
		sec, err2 := strconv.ParseFloat(parts[1], 64)
		if err1 != nil || err2 != nil || m < 0 || sec < 0 {
			return 0, false
		}
		return m*60 + sec, true
	case 3:
		h, err1 := strconv.ParseFloat(parts[0], 64)
		m, err2 := strconv.ParseFloat(parts[1], 64)
		sec, err3 := strconv.ParseFloat(parts[2], 64)
		if err1 != nil || err2 != nil || err3 != nil || h < 0 || m < 0 || sec < 0 {
			return 0, false
		}
		return h*3600 + m*60 + sec, true
	default:
		return 0, false
	}
}

func nextPlaybackRate(cur float64) float64 {
	switch {
	case math.Abs(cur-1.0) < 0.05:
		return 1.5
	case math.Abs(cur-1.5) < 0.05:
		return 2.0
	case math.Abs(cur-2.0) < 0.05:
		return 0.5
	default:
		return 1.0
	}
}

// ---------- Standalone Floating Video Preview Dialog ----------

// OpenPreviewModal opens a standalone floating video player dialog for path (optionally linked to a queue taskID).
// Must be called on the UI main thread.
func (st *AppState) OpenPreviewModal(path, taskID string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	// Pause inline clip player if active so audio never overlaps
	if st.previewPlayer != nil && st.previewPlayer.Playing() {
		st.previewPlayer.Pause()
	}
	if st.modalPlayer != nil {
		st.modalPlayer.Close()
		st.modalPlayer = nil
	}

	st.PreviewModalPath.Set(path)
	st.PreviewModalTaskID.Set(taskID)
	st.PreviewModalError.Set("")
	st.PreviewModalScrubSec.Set(0)
	st.PreviewModalDuration.Set(0)

	// Seed duration from queue if already probed
	for _, t := range st.Queue.List() {
		if (taskID != "" && t.ID == taskID) || t.FilePath == path {
			if t.DurationSeconds > 0 {
				st.PreviewModalDuration.Set(t.DurationSeconds)
			}
			break
		}
	}

	if _, err := os.Stat(path); err == nil {
		p, openErr := video.Open(path)
		if openErr != nil {
			st.PreviewModalError.Set(st.T(
				"原生解码器不支持该格式：",
				"Native decoder unsupported: ",
			) + openErr.Error())
		} else {
			p.SetMuted(st.PreviewModalMuted.Peek())
			p.SetRate(st.PreviewModalRate.Peek())
			p.Play()
			st.modalPlayer = p
			if d := p.Duration().Seconds(); d > 0 {
				st.PreviewModalDuration.Set(d)
			}
		}

		// Probe duration asynchronously with ffprobe as fallback
		fpBin, _ := ffmpeg.ResolveBinary("ffprobe", st.FFprobePath.Peek())
		if fpBin != "" {
			go func(target string) {
				if info, err := ffmpeg.Probe(context.Background(), fpBin, target); err == nil && info.DurationSeconds > 0 {
					st.PostUI(func() {
						if st.PreviewModalPath.Peek() == target && st.PreviewModalDuration.Peek() <= 0 {
							st.PreviewModalDuration.Set(info.DurationSeconds)
						}
					})
				}
			}(path)
		}
	} else {
		st.PreviewModalError.Set(st.T("本地文件不存在，无法播放预览", "Local file not found; cannot play preview"))
	}

	st.PreviewModalOpen.Set(true)
	st.PreviewModalRev.Update(func(v int) int { return v + 1 })
}

// ClosePreviewModal closes the floating preview dialog and releases its native player.
func (st *AppState) ClosePreviewModal() {
	if st.modalPlayer != nil {
		st.modalPlayer.Close()
		st.modalPlayer = nil
	}
	st.PreviewModalOpen.Set(false)
	st.PreviewModalPath.Set("")
	st.PreviewModalTaskID.Set("")
	st.PreviewModalError.Set("")
	st.PreviewModalDuration.Set(0)
	st.PreviewModalScrubSec.Set(0)
	st.PreviewModalRev.Update(func(v int) int { return v + 1 })
}

// SeekModalPlayer jumps the floating preview player to sec.
func (st *AppState) SeekModalPlayer(sec float64) {
	if sec < 0 {
		sec = 0
	}
	if dur := st.PreviewModalDuration.Peek(); dur > 0 && sec > dur {
		sec = dur
	}
	if st.modalPlayer != nil {
		st.modalPlayer.Seek(time.Duration(sec * float64(time.Second)))
	}
	st.PreviewModalScrubSec.Set(sec)
}

// CycleModalPreviewRate cycles the floating player speed through 1x -> 1.5x -> 2x -> 0.5x.
func (st *AppState) CycleModalPreviewRate() float64 {
	next := nextPlaybackRate(st.PreviewModalRate.Peek())
	st.PreviewModalRate.Set(next)
	if st.modalPlayer != nil {
		st.modalPlayer.SetRate(next)
	}
	return next
}

// mountPreviewDialog mounts the global floating video preview modal inside renderShell.
func mountPreviewDialog(st *AppState) {
	// Release native player whenever the modal is dismissed via Esc or backdrop click
	ui.Watch(st.PreviewModalOpen.Get, func(open, prev bool) {
		if !open && prev && st.modalPlayer != nil {
			st.modalPlayer.Close()
			st.modalPlayer = nil
			st.PreviewModalRev.Update(func(v int) int { return v + 1 })
		}
	})

	ui.Dialog(st.PreviewModalOpen, func(panel ui.Element) {
		panel.Style(s.Width(680))

		ui.Dynamic(func() {
			_ = st.PreviewModalRev.Get()
			videoPath := st.PreviewModalPath.Get()
			taskID := st.PreviewModalTaskID.Get()
			errMsg := st.PreviewModalError.Get()
			player := st.modalPlayer

			title := st.T("视频预览", "Video Preview")
			if videoPath != "" {
				title = filepath.Base(videoPath)
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				// Modal Header
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(title).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Semibold), s.SingleLine(true))
					if taskID != "" {
						ui.Button(st.T("去裁剪此视频", "Clip This Video")).OnClick(func() {
							tid := taskID
							st.ClosePreviewModal()
							st.Page.Set("config")
							st.ConfigTab.Set("clip")
							st.ClipPreviewExpanded.Set(true)
							st.SelectClipTargetTask(tid)
						})
					}
					ui.Button(st.T("关闭", "Close")).OnClick(func() {
						st.ClosePreviewModal()
					})
				})

				// Video Stage
				if player != nil {
					ui.Watch(func() float64 { return player.Duration().Seconds() }, func(d, _ float64) {
						if d > 0 && st.PreviewModalDuration.Peek() <= 0 {
							st.PreviewModalDuration.Set(d)
						}
					})
					ui.Watch(func() float64 { return player.Position().Seconds() }, func(v, _ float64) {
						st.PreviewModalScrubSec.Set(v)
					})
					ui.Watch(st.PreviewModalScrubSec.Get, func(v, _ float64) {
						if math.Abs(v-player.Position().Seconds()) > 0.3 {
							player.Seek(time.Duration(v * float64(time.Second)))
						}
					})

					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(360),
						s.Radius(8),
						s.Overflow(s.Clip),
						s.Background(s.RGB(14, 15, 20)),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Video(player).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				} else if errMsg != "" {
					ui.Box().Style(s.Width(s.Fill), s.Padding(12), s.Radius(8), s.Background(colWarnBg)).Children(func() {
						ui.Text(errMsg).Style(s.FontSize(12), s.TextColor(colWarnText))
					})
				}

				// Playhead Scrubber
				ui.Dynamic(func() {
					dur := st.PreviewModalDuration.Get()
					if player != nil && dur > 0 {
						ui.Slider(st.PreviewModalScrubSec, 0, dur).Label(st.T("播放进度", "Playhead")).Style(s.Width(s.Fill))
					}
				})

				// Transport Controls: build buttons ONCE with reactive label closures so 250ms Position() ticks never tear down buttons mid-click.
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					if player != nil {
						ui.PrimaryButton(func() string {
							if player.IsPlaying() {
								return "⏸"
							}
							return "▶"
						}).OnClick(func() {
							if player.Playing() {
								player.Pause()
							} else {
								player.Play()
							}
						})
						ui.Button("-5s").OnClick(func() {
							st.SeekModalPlayer(player.Position().Seconds() - 5)
						})
						ui.Button("+5s").OnClick(func() {
							st.SeekModalPlayer(player.Position().Seconds() + 5)
						})
						ui.Button(func() string {
							if st.PreviewModalMuted.Get() {
								return "🔇"
							}
							return "🔊"
						}).OnClick(func() {
							next := !st.PreviewModalMuted.Peek()
							st.PreviewModalMuted.Set(next)
							player.SetMuted(next)
						})
						ui.Button(func() string {
							return fmt.Sprintf("%gx", st.PreviewModalRate.Get())
						}).OnClick(func() {
							st.CycleModalPreviewRate()
						})
					}
					ui.Spacer()
					ui.Text(func() string {
						dur := st.PreviewModalDuration.Get()
						var posSec float64
						if player != nil {
							posSec = player.Position().Seconds()
							if dur <= 0 {
								dur = player.Duration().Seconds()
							}
						} else {
							posSec = st.PreviewModalScrubSec.Get()
						}
						return fmt.Sprintf("%s / %s", FormatClipTimestamp(posSec), FormatClipTimestamp(dur))
					}).Style(
						s.Font("monospace"),
						s.FontSize(11),
						s.TextColor(s.Palette.TextMuted),
					)
				})
			})
		})
	})
}

// ---------- Clip Tab Inline Preview & Per-Task Independent Clip ----------

// ClosePreviewVideo stops and releases the Clip tab's inline video player.
func (st *AppState) ClosePreviewVideo() {
	if st.previewPlayer != nil {
		st.previewPlayer.Close()
		st.previewPlayer = nil
	}
	st.PreviewVideoPath.Set("")
	st.PreviewVideoError.Set("")
	st.PreviewVideoDuration.Set(0)
	st.PreviewScrubSec.Set(0)
	st.ClipRangeStartSec.Set(0)
	st.ClipRangeEndSec.Set(0)
	st.PreviewPlayerRev.Update(func(v int) int { return v + 1 })
}

// OpenPreviewVideo loads path into the Clip tab's inline video player and initializes visual clip range bounds.
// Must be called on the UI main thread.
func (st *AppState) OpenPreviewVideo(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	if st.previewPlayer != nil {
		st.previewPlayer.Close()
		st.previewPlayer = nil
	}
	st.PreviewVideoPath.Set(path)
	st.PreviewVideoError.Set("")
	st.PreviewScrubSec.Set(0)

	var seededDur float64
	for _, t := range st.Queue.List() {
		if t.FilePath == path && t.DurationSeconds > 0 {
			seededDur = t.DurationSeconds
			break
		}
	}
	st.setPreviewDuration(seededDur)

	if _, err := os.Stat(path); err == nil {
		p, openErr := video.Open(path)
		if openErr != nil {
			st.PreviewVideoError.Set(st.T(
				"原生解码器不支持该格式，已切换为 ffprobe 时长选段：",
				"Native decoder unsupported; using ffprobe duration: ",
			) + openErr.Error())
		} else {
			p.Pause()
			p.SetMuted(st.PreviewMuted.Peek())
			p.SetRate(st.PreviewRate.Peek())
			st.previewPlayer = p
			if d := p.Duration().Seconds(); d > 0 {
				st.setPreviewDuration(d)
			}
		}

		fpBin, _ := ffmpeg.ResolveBinary("ffprobe", st.FFprobePath.Peek())
		if fpBin != "" {
			go func(target string) {
				if info, err := ffmpeg.Probe(context.Background(), fpBin, target); err == nil && info.DurationSeconds > 0 {
					st.PostUI(func() {
						if st.PreviewVideoPath.Peek() == target {
							st.setPreviewDuration(info.DurationSeconds)
						}
					})
				}
			}(path)
		}
	} else {
		st.PreviewVideoError.Set(st.T("本地文件不存在，仅展示时间轴选段参数", "Local file not found; showing range controls only"))
	}

	st.PreviewPlayerRev.Update(func(v int) int { return v + 1 })
}

// SelectClipTargetTask binds the Clip workbench to a specific queued task (or "" for global default).
func (st *AppState) SelectClipTargetTask(taskID string) {
	st.ClipTargetTaskID.Set(taskID)
	if taskID == "" {
		st.ClosePreviewVideo()
		return
	}
	task, ok := st.Queue.Get(taskID)
	if !ok {
		st.ClipTargetTaskID.Set("")
		return
	}
	if task.HasCustomClip && task.Config.Clip != nil {
		st.ClipEnabled.Set(true)
		if task.Config.Clip.ClipMode != "" {
			st.ClipMode.Set(task.Config.Clip.ClipMode)
		}
		st.ClipStart.Set(task.Config.Clip.StartTime)
		st.ClipEnd.Set(task.Config.Clip.EndTimeOrDuration)
		st.ClipUseCopy.Set(task.Config.Clip.UseCopyCodec)
	}
	if st.ClipPreviewExpanded.Peek() {
		st.OpenPreviewVideo(task.FilePath)
	} else {
		st.PreviewVideoPath.Set(task.FilePath)
		st.setPreviewDuration(task.DurationSeconds)
	}
}

// ToggleClipPreview expands or collapses the inline preview player in the Clip tab.
func (st *AppState) ToggleClipPreview() {
	next := !st.ClipPreviewExpanded.Peek()
	st.ClipPreviewExpanded.Set(next)
	if !next {
		if st.previewPlayer != nil && st.previewPlayer.Playing() {
			st.previewPlayer.Pause()
		}
		return
	}
	// Expanding: load selected queue task or auto-select the first queued task
	tid := st.ClipTargetTaskID.Peek()
	if tid != "" {
		if task, ok := st.Queue.Get(tid); ok {
			st.OpenPreviewVideo(task.FilePath)
			return
		}
	}
	tasks := st.Queue.List()
	if len(tasks) > 0 {
		st.ClipTargetTaskID.Set(tasks[0].ID)
		st.OpenPreviewVideo(tasks[0].FilePath)
	}
}

// SaveClipToSelectedTask persists the current clip settings exclusively onto the selected queue task.
func (st *AppState) SaveClipToSelectedTask() bool {
	tid := st.ClipTargetTaskID.Peek()
	if tid == "" {
		st.Notify(st.T("请先选择一个队列中的视频", "Select a queued video first"))
		return false
	}
	task, ok := st.Queue.Get(tid)
	if !ok {
		st.Notify(st.T("所选任务已不在队列中", "Selected task is no longer in queue"))
		return false
	}
	start := strings.TrimSpace(st.ClipStart.Peek())
	end := strings.TrimSpace(st.ClipEnd.Peek())
	if start == "" && end == "" {
		st.Notify(st.T("请先设置起始或结束时间", "Set start or end time first"))
		return false
	}
	task.Config.Clip = &model.ClipConfig{
		ClipMode:          st.ClipMode.Peek(),
		StartTime:         start,
		EndTimeOrDuration: end,
		UseCopyCodec:      st.ClipUseCopy.Peek(),
	}
	task.HasCustomClip = true
	st.Bump()
	st.Notify(fmt.Sprintf(st.T("已为 %s 保存独立裁剪区间", "Saved custom clip for %s"), task.FileName))
	return true
}

// ClearTaskCustomClip removes the independent clip override from the selected queue task.
func (st *AppState) ClearTaskCustomClip() bool {
	tid := st.ClipTargetTaskID.Peek()
	if tid == "" {
		return false
	}
	task, ok := st.Queue.Get(tid)
	if !ok {
		return false
	}
	task.Config.Clip = nil
	task.HasCustomClip = false
	st.Bump()
	st.Notify(fmt.Sprintf(st.T("已清除 %s 的独立裁剪配置", "Cleared custom clip for %s"), task.FileName))
	return true
}

func (st *AppState) setPreviewDuration(dur float64) {
	if dur <= 0 {
		st.PreviewVideoDuration.Set(0)
		st.ClipRangeStartSec.Set(0)
		st.ClipRangeEndSec.Set(0)
		return
	}
	st.PreviewVideoDuration.Set(dur)
	start := 0.0
	end := dur
	if v, ok := ParseClipTimestamp(st.ClipStart.Peek()); ok && v >= 0 && v < dur {
		start = v
	}
	if v, ok := ParseClipTimestamp(st.ClipEnd.Peek()); ok && v > start && v <= dur {
		if st.ClipMode.Peek() == "extract" {
			if dur-v > start {
				end = dur - v
			}
		} else {
			end = v
		}
	}
	st.ClipRangeStartSec.Set(start)
	st.ClipRangeEndSec.Set(end)
}

// SyncClipRangeToText writes visual range [startSec, endSec] into ClipStart/ClipEnd and enables ClipEnabled.
func (st *AppState) SyncClipRangeToText(startSec, endSec float64) {
	dur := st.PreviewVideoDuration.Peek()
	if startSec < 0 {
		startSec = 0
	}
	if dur > 0 && endSec > dur {
		endSec = dur
	}
	if endSec < startSec {
		endSec = startSec
	}
	st.ClipStart.Set(FormatClipTimestamp(startSec))
	if st.ClipMode.Peek() == "extract" && dur > 0 {
		tail := math.Max(0, dur-endSec)
		st.ClipEnd.Set(FormatClipTimestamp(tail))
	} else {
		st.ClipEnd.Set(FormatClipTimestamp(endSec))
	}
	st.ClipEnabled.Set(true)
}

// SetClipInPoint marks the clip start at sec (clamped to current end) and syncs text fields.
func (st *AppState) SetClipInPoint(sec float64) {
	dur := st.PreviewVideoDuration.Peek()
	if sec < 0 {
		sec = 0
	}
	if dur > 0 && sec > dur {
		sec = dur
	}
	end := st.ClipRangeEndSec.Peek()
	if end <= 0 && dur > 0 {
		end = dur
	}
	if sec > end {
		end = sec
		st.ClipRangeEndSec.Set(end)
	}
	st.ClipRangeStartSec.Set(sec)
	st.SyncClipRangeToText(sec, end)
}

// SetClipOutPoint marks the clip end at sec (clamped to current start) and syncs text fields.
func (st *AppState) SetClipOutPoint(sec float64) {
	dur := st.PreviewVideoDuration.Peek()
	if sec < 0 {
		sec = 0
	}
	if dur > 0 && sec > dur {
		sec = dur
	}
	start := st.ClipRangeStartSec.Peek()
	if sec < start {
		start = sec
		st.ClipRangeStartSec.Set(start)
	}
	st.ClipRangeEndSec.Set(sec)
	st.SyncClipRangeToText(start, sec)
}

// SeekPreviewPlayer jumps the inline clip video player to sec.
func (st *AppState) SeekPreviewPlayer(sec float64) {
	if sec < 0 {
		sec = 0
	}
	if dur := st.PreviewVideoDuration.Peek(); dur > 0 && sec > dur {
		sec = dur
	}
	if st.previewPlayer != nil {
		st.previewPlayer.Seek(time.Duration(sec * float64(time.Second)))
	}
	st.PreviewScrubSec.Set(sec)
}

// PreviewPlaySelectedRange seeks to ClipRangeStartSec and begins playback.
func (st *AppState) PreviewPlaySelectedRange() {
	start := st.ClipRangeStartSec.Peek()
	st.SeekPreviewPlayer(start)
	if st.previewPlayer != nil {
		st.previewPlayer.Play()
	}
}

// CyclePreviewRate cycles inline clip player speed through 1x -> 1.5x -> 2x -> 0.5x.
func (st *AppState) CyclePreviewRate() float64 {
	next := nextPlaybackRate(st.PreviewRate.Peek())
	st.PreviewRate.Set(next)
	if st.previewPlayer != nil {
		st.previewPlayer.SetRate(next)
	}
	return next
}

// renderClipWorkbench renders the queue-only Clip workbench with default-collapsed preview and per-task clip overrides.
func renderClipWorkbench(st *AppState) {
	ui.Column().Style(cardStyle()).Children(func() {
		// Top bar: Title + Enable toggle + Collapse/Expand Preview toggle
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Text(st.T("视频裁剪与预览", "Video Clipping & Preview")).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Switch(st.ClipEnabled, st.T("启用全局裁剪", "Enable Global Clip"))
			ui.Spacer()
			ui.Dynamic(func() {
				expanded := st.ClipPreviewExpanded.Get()
				label := st.T("展开播放器预览", "Expand Preview")
				if expanded {
					label = st.T("收起播放器预览", "Collapse Preview")
				}
				ui.Button(label).OnClick(func() {
					st.ToggleClipPreview()
				})
			})
		})

		// Queue-only video selector (no external "Open File" picker)
		ui.Dynamic(func() {
			_ = st.Revision.Get()
			tasks := st.Queue.List()
			targetID := st.ClipTargetTaskID.Get()

			if len(tasks) == 0 {
				ui.Row().Style(
					s.Width(s.Fill),
					s.PaddingX(12),
					s.PaddingY(8),
					s.Radius(8),
					s.Align(s.Center),
					s.Gap(10),
					s.Background(colCodeBg),
				).Children(func() {
					ui.Text(st.T("队列中暂无视频，请先在「任务队列」导入后再选择裁剪目标。", "No videos in queue. Import files in Task Queue first to clip.")).Style(
						s.Grow(1),
						s.FontSize(12),
						s.TextColor(s.Palette.TextMuted),
					)
					ui.Button(st.T("前往任务队列", "Go to Queue")).OnClick(func() {
						st.Page.Set("queue")
					})
				})
				return
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Text(st.T("选择队列视频：", "Queue Target:")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))

					// Global scope pill
					globalBg := colNeutralBg
					globalFg := colNeutralText
					if targetID == "" {
						globalBg = s.Palette.Selection
						globalFg = s.Palette.Accent
					}
					ui.ButtonBase().Style(
						s.PaddingX(10),
						s.PaddingY(4),
						s.Radius(999),
						s.Cursor(s.CursorPointer),
						s.Background(globalBg),
					).OnClick(func() {
						st.SelectClipTargetTask("")
					}).Children(func() {
						ui.Text(st.T("全局默认", "Global Default")).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(globalFg))
					})

					// Queued task pills
					for i, task := range tasks {
						t := task
						isSel := targetID == t.ID
						bg := colNeutralBg
						fg := colNeutralText
						if isSel {
							bg = s.Palette.Selection
							fg = s.Palette.Accent
						}
						label := fmt.Sprintf("%d. %s", i+1, t.FileName)
						if t.HasCustomClip {
							label += " ★"
						}
						ui.ButtonBase().Style(
							s.PaddingX(10),
							s.PaddingY(4),
							s.Radius(999),
							s.Cursor(s.CursorPointer),
							s.Background(bg),
						).OnClick(func() {
							st.SelectClipTargetTask(t.ID)
						}).Children(func() {
							ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(fg))
						})
					}
				})

				// Per-task independent clip action bar when a specific queued task is selected
				if targetID != "" {
					if selTask, ok := st.Queue.Get(targetID); ok {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
							statusText := st.T("当前编辑：", "Editing: ") + selTask.FileName
							if selTask.HasCustomClip && selTask.Config.Clip != nil {
								statusText += fmt.Sprintf(st.T("（已设独立裁剪 %s → %s）", " (Custom clip %s → %s)"), selTask.Config.Clip.StartTime, selTask.Config.Clip.EndTimeOrDuration)
							}
							ui.Text(statusText).Style(s.Grow(1), s.FontSize(11), s.TextColor(s.Palette.Accent))
							ui.PrimaryButton(st.T("保存为此视频独立裁剪", "Save Custom Clip")).OnClick(func() {
								st.SaveClipToSelectedTask()
							})
							if selTask.HasCustomClip {
								ui.Button(st.T("清除独立裁剪", "Clear Custom Clip")).OnClick(func() {
									st.ClearTaskCustomClip()
								})
							}
						})
					}
				}
			})
		})

		// Collapsible inline video stage & timeline (collapsed by default)
		ui.Dynamic(func() {
			if !st.ClipPreviewExpanded.Get() {
				return
			}
			_ = st.PreviewPlayerRev.Get()
			videoPath := st.PreviewVideoPath.Get()
			errMsg := st.PreviewVideoError.Get()
			player := st.previewPlayer
			if videoPath == "" {
				ui.Box().Style(s.Width(s.Fill), s.PaddingX(12), s.PaddingY(8), s.Radius(8), s.Background(colCodeBg)).Children(func() {
					ui.Text(st.T("请先在上方点击选择一个队列中的视频以加载预览。", "Select a queued video above to load preview.")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				return
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				if player != nil {
					ui.Watch(func() float64 { return player.Duration().Seconds() }, func(d, _ float64) {
						if d > 0 && st.PreviewVideoDuration.Peek() <= 0 {
							st.setPreviewDuration(d)
						}
					})
					ui.Watch(func() float64 { return player.Position().Seconds() }, func(v, _ float64) {
						st.PreviewScrubSec.Set(v)
					})
					ui.Watch(st.PreviewScrubSec.Get, func(v, _ float64) {
						if math.Abs(v-player.Position().Seconds()) > 0.3 {
							player.Seek(time.Duration(v * float64(time.Second)))
						}
					})

					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(180),
						s.Radius(8),
						s.Overflow(s.Clip),
						s.Background(s.RGB(14, 15, 20)),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Video(player).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				} else if errMsg != "" {
					ui.Box().Style(s.Width(s.Fill), s.PaddingX(10), s.PaddingY(6), s.Radius(6), s.Background(colWarnBg)).Children(func() {
						ui.Text(errMsg).Style(s.FontSize(11), s.TextColor(colWarnText))
					})
				}

				// Unified single-row transport + In/Out markers: build buttons ONCE with reactive label closures (no teardown on 250ms Position ticks).
				currentPos := func() float64 {
					if player != nil {
						return player.Position().Seconds()
					}
					return st.PreviewScrubSec.Peek()
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					if player != nil {
						ui.PrimaryButton(func() string {
							if player.IsPlaying() {
								return "⏸"
							}
							return "▶"
						}).OnClick(func() {
							if player.Playing() {
								player.Pause()
							} else {
								player.Play()
							}
						})
						ui.Button("-1s").OnClick(func() {
							st.SeekPreviewPlayer(player.Position().Seconds() - 1)
						})
						ui.Button("+1s").OnClick(func() {
							st.SeekPreviewPlayer(player.Position().Seconds() + 1)
						})
						ui.Button(func() string {
							if st.PreviewMuted.Get() {
								return "🔇"
							}
							return "🔊"
						}).OnClick(func() {
							next := !st.PreviewMuted.Peek()
							st.PreviewMuted.Set(next)
							player.SetMuted(next)
						})
						ui.Button(func() string {
							return fmt.Sprintf("%gx", st.PreviewRate.Get())
						}).OnClick(func() {
							st.CyclePreviewRate()
						})
					}

					ui.Text(func() string {
						dur := st.PreviewVideoDuration.Get()
						var posSec float64
						if player != nil {
							posSec = player.Position().Seconds()
							if dur <= 0 {
								dur = player.Duration().Seconds()
							}
						} else {
							posSec = st.PreviewScrubSec.Get()
						}
						return fmt.Sprintf("%s / %s", FormatClipTimestamp(posSec), FormatClipTimestamp(dur))
					}).Style(
						s.Font("monospace"),
						s.FontSize(11),
						s.TextColor(s.Palette.TextMuted),
					)
					ui.Spacer()

					ui.Button(st.T("入点", "In")).OnClick(func() {
						st.SetClipInPoint(currentPos())
					})
					ui.Button(st.T("出点", "Out")).OnClick(func() {
						st.SetClipOutPoint(currentPos())
					})
					if player != nil {
						ui.Button(st.T("试播", "Play Range")).OnClick(func() {
							st.PreviewPlaySelectedRange()
						})
					}
					ui.Button(st.T("重置", "Reset")).OnClick(func() {
						if dur := st.PreviewVideoDuration.Peek(); dur > 0 {
							st.ClipRangeStartSec.Set(0)
							st.ClipRangeEndSec.Set(dur)
							st.SyncClipRangeToText(0, dur)
						}
					})
				})

				// Compact scrub + range sliders
				ui.Dynamic(func() {
					dur := st.PreviewVideoDuration.Get()
					if dur <= 0 {
						return
					}

					type clipRange struct{ lo, hi float64 }
					watchMounted := false
					ui.Watch(func() clipRange {
						return clipRange{st.ClipRangeStartSec.Get(), st.ClipRangeEndSec.Get()}
					}, func(r, _ clipRange) {
						if !watchMounted {
							watchMounted = true
							return
						}
						st.SyncClipRangeToText(r.lo, r.hi)
					})

					ui.Column().Style(s.Width(s.Fill), s.PaddingX(10), s.PaddingY(8), s.Gap(6), s.Radius(8), s.Background(colCodeBg)).Children(func() {
						if player != nil {
							ui.Slider(st.PreviewScrubSec, 0, dur).Label(st.T("播放进度", "Playhead")).Style(s.Width(s.Fill))
						}
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text(filepath.Base(videoPath)).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
							ui.Spacer()
							ui.Dynamic(func() {
								lo := st.ClipRangeStartSec.Get()
								hi := st.ClipRangeEndSec.Get()
								ui.Text(fmt.Sprintf("%s → %s (%.1fs)", FormatClipTimestamp(lo), FormatClipTimestamp(hi), math.Max(0, hi-lo))).Style(
									s.Font("monospace"),
									s.FontSize(10),
									s.FontWeight(s.Semibold),
									s.TextColor(s.Palette.Accent),
								)
							})
						})
						ui.RangeSlider(st.ClipRangeStartSec, st.ClipRangeEndSec, 0, dur, 0.1).
							Label(st.T("裁剪起止区间", "Clip Range")).
							Style(s.Width(s.Fill))
					})
				})
			})
		})

		ui.Divider()

		// Compact single-row clip parameters
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(10)).Children(func() {
			fieldCol(st.T("模式 (cut 截取 / extract 去首尾)", "Mode"), func() {
				ui.Select(st.ClipMode, []string{"cut", "extract"})
			})
			fieldCol(st.T("起始时间", "Start"), func() {
				ui.TextInput(st.ClipStart).Placeholder("0:00:05.000")
			})
			fieldCol(st.T("结束时间 / 去片尾", "End / Tail"), func() {
				ui.TextInput(st.ClipEnd).Placeholder("0:01:30.000")
			})
			ui.Box().Style(s.PaddingBottom(6)).Children(func() {
				ui.Switch(st.ClipUseCopy, st.T("无损 -c copy", "Copy"))
			})
		})
	})
}
