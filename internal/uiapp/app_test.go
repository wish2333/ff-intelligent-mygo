package uiapp

import (
	"os"
	"strings"
	"testing"

	"ff-intelligent-mygo/internal/model"

	"github.com/egoist/mygo/ui"
)

func isolateTestEnv(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
}

func TestRootViewAllSevenPagesNavigation(t *testing.T) {
	isolateTestEnv(t)
	tt := ui.NewTester(RootView, 1220, 780)

	if !tt.HasText("FF Intelligent") || !tt.HasText("任务队列") {
		t.Fatalf("expected sidebar and queue page on startup, got: %q", tt.Texts())
	}

	// 1. Command Config + 3 sub-tabs + Copy Command feedback
	if err := tt.Click("命令配置"); err != nil {
		t.Fatalf("click 命令配置 failed: %v", err)
	}
	if !tt.HasText("编码与质量参数") {
		t.Fatalf("expected transcode tab on Command Config page, got: %q", tt.Texts())
	}
	if err := tt.Click("复制命令"); err != nil {
		t.Fatalf("click 复制命令 failed: %v", err)
	}
	if !tt.HasText("已复制命令到剪贴板") {
		t.Fatalf("expected copy toast feedback, got: %q", tt.Texts())
	}
	if err := tt.Click("滤镜与画幅"); err != nil {
		t.Fatalf("click 滤镜与画幅 failed: %v", err)
	}
	if !tt.HasText("画面滤镜、横竖屏转换与音频处理") {
		t.Fatalf("expected filters tab content, got: %q", tt.Texts())
	}
	if err := tt.Click("视频裁剪"); err != nil {
		t.Fatalf("click 视频裁剪 failed: %v", err)
	}
	if !tt.HasText("视频裁剪与预览") {
		t.Fatalf("expected clip tab content, got: %q", tt.Texts())
	}

	// 2. Audio & Subtitles (AvsMix)
	if err := tt.Click("音视频混流"); err != nil {
		t.Fatalf("click 音视频混流 failed: %v", err)
	}
	if !tt.HasText("音视频混流与字幕压制") || !tt.HasText("实时混流命令预览") {
		t.Fatalf("expected AvsMix page content, got: %q", tt.Texts())
	}

	// 3. Video Merge
	if err := tt.Click("多视频合并"); err != nil {
		t.Fatalf("click 多视频合并 failed: %v", err)
	}
	if !tt.HasText("多视频合并列表（支持拖入与上下重排）") || !tt.HasText("实时合并命令预览") {
		t.Fatalf("expected Merge page content, got: %q", tt.Texts())
	}

	// 4. Custom Command
	if err := tt.Click("自定义命令"); err != nil {
		t.Fatalf("click 自定义命令 failed: %v", err)
	}
	if !tt.HasText("自定义 FFmpeg 参数") || !tt.HasText("实时自定义命令预览") {
		t.Fatalf("expected Custom Command page content, got: %q", tt.Texts())
	}

	// 5. Auto-Cut (Auto-Editor)
	if err := tt.Click("智能剪辑"); err != nil {
		t.Fatalf("click 智能剪辑 failed: %v", err)
	}
	if !tt.HasText("智能自动剪辑 (Auto-Editor)") || !tt.HasText("实时 Auto-Editor 命令预览") {
		t.Fatalf("expected AutoCut page content, got: %q", tt.Texts())
	}

	// 6. Settings + Bilingual English toggle
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("click 设置 failed: %v", err)
	}
	if !tt.HasText("外部工具路径与环境检测") || !tt.HasText("压制任务运行时防止系统休眠 (Power.KeepAwake)") {
		t.Fatalf("expected settings page content, got: %q", tt.Texts())
	}
	if err := tt.Click("English"); err != nil {
		t.Fatalf("click English failed: %v", err)
	}
	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "External Binaries & Environment") ||
		!strings.Contains(joined, "Task Queue") ||
		!strings.Contains(joined, "Video Merge") ||
		!strings.Contains(joined, "Auto-Cut") {
		t.Fatalf("expected English UI after language toggle, got: %s", joined)
	}
}

func TestImportFilesCompletedMetricsAndFilters(t *testing.T) {
	isolateTestEnv(t)
	var st *AppState
	tt := ui.NewTester(func() {
		st = NewAppState()
		st.ApplyTheme(st.Theme.Get())
		renderShell(st)
	}, 1220, 780)

	// Simulate importing files from a background goroutine via PostUI
	done := make(chan struct{})
	go func() {
		defer close(done)
		st.PostUI(func() {
			st.AddFiles([]string{"/tmp/demo_clip_1.mp4", "/tmp/demo_clip_2.mp4"})
		})
	}()
	<-done
	tt.Frame()

	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "demo_clip_1.mp4") || !strings.Contains(joined, "demo_clip_2.mp4") {
		t.Fatalf("expected imported files to render in queue without crashing, got: %s", joined)
	}

	// Simulate a completed task with size compression metrics and output file path
	st.PostUI(func() {
		tasks := st.Queue.List()
		if len(tasks) > 0 {
			tasks[0].FileSizeBytes = 100 * 1024 * 1024
			tasks[0].OutputFileSizeBytes = 60 * 1024 * 1024
			tasks[0].OutputPath = "/tmp/demo_clip_1_out.mp4"
			_, _ = tasks[0].Transition(model.StateRunning)
			_, _ = tasks[0].Transition(model.StateCompleted)
			st.Bump()
		}
	})
	tt.Frame()

	joined = strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "60.0 MB (-40.0%)") || !strings.Contains(joined, "定位文件") {
		t.Fatalf("expected completed compression metric and reveal button, got: %s", joined)
	}

	// Verify status filter pill works ("已完成 1" should hide pending demo_clip_2.mp4)
	st.PostUI(func() {
		st.QueueFilter.Set("completed")
	})
	tt.Frame()
	joined = strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "demo_clip_1.mp4") || strings.Contains(joined, "demo_clip_2.mp4") {
		t.Fatalf("expected completed filter to show only demo_clip_1.mp4, got: %s", joined)
	}

	// Switch to Merge page, populate clips, and verify reordering
	if err := tt.Click("多视频合并"); err != nil {
		t.Fatalf("click 多视频合并 failed: %v", err)
	}
	st.PostUI(func() {
		st.MergeFiles.Set([]string{"/tmp/a.mp4", "/tmp/b.mp4"})
		st.MoveMergeFile(1, -1)
	})
	tt.Frame()

	got := st.MergeFiles.Get()
	if len(got) != 2 || got[0] != "/tmp/b.mp4" || got[1] != "/tmp/a.mp4" {
		t.Fatalf("expected reordered merge files [/tmp/b.mp4 /tmp/a.mp4], got: %v", got)
	}
}

func TestP0P1P2UXFeatures(t *testing.T) {
	isolateTestEnv(t)
	var st *AppState
	tt := ui.NewTester(func() {
		st = NewAppState()
		st.ApplyTheme(st.Theme.Get())
		renderShell(st)
	}, 1220, 780)

	// P0: Encoder intelligence + Quick Remux + Custom codec free-text
	if err := tt.Click("命令配置"); err != nil {
		t.Fatalf("click 命令配置 failed: %v", err)
	}
	st.PostUI(func() {
		st.VideoCodec.Set("libx265")
		st.OnVideoCodecChange("libx265")
	})
	tt.Frame()
	if st.QualityMode.Get() != "crf" || st.QualityValue.Get() != "24" {
		t.Fatalf("expected libx265 auto-quality crf/24, got %s/%s", st.QualityMode.Get(), st.QualityValue.Get())
	}

	st.PostUI(func() {
		st.EnableQuickRemux()
	})
	tt.Frame()
	if st.VideoCodec.Get() != "copy" || st.AudioCodec.Get() != "copy" || st.QualityMode.Get() != "" {
		t.Fatalf("expected Quick Remux to set copy/copy and clear quality mode")
	}

	// P1: Target File Size MB Calculator
	if err := tt.Click("目标体积与试压"); err != nil {
		t.Fatalf("click 目标体积与试压 failed: %v", err)
	}
	st.PostUI(func() {
		st.VideoCodec.Set("libx264")
		st.AudioCodec.Set("aac")
		st.AudioBitrate.Set("128k")
		st.TargetSizeMB.Set("25")
		st.CalcDurationSec.Set("100")
		st.CalculateTargetBitrate()
		st.ApplyCalculatedBitrate()
	})
	tt.Frame()
	if st.VideoBitrate.Get() == "" || st.QualityMode.Get() != "" {
		t.Fatalf("expected calculated video bitrate applied and QualityMode cleared, got bitrate=%q qm=%q", st.VideoBitrate.Get(), st.QualityMode.Get())
	}

	// P1: Media Inspector renders on Custom Command page
	if err := tt.Click("自定义命令"); err != nil {
		t.Fatalf("click 自定义命令 failed: %v", err)
	}
	if !tt.HasText("媒体信息探测器 (ffprobe)") {
		t.Fatalf("expected Media Inspector panel on Custom Command page")
	}

	// P2: Queue reordering + Multi-select + Running ETA display
	if err := tt.Click("任务队列"); err != nil {
		t.Fatalf("click 任务队列 failed: %v", err)
	}
	st.PostUI(func() {
		st.AddFiles([]string{"/tmp/first.mp4", "/tmp/second.mp4"})
		tasks := st.Queue.List()
		n := len(tasks)
		if n >= 2 {
			idSecond := tasks[n-1].ID
			st.Queue.MoveTask(idSecond, -1)
			st.ToggleTaskSelected(idSecond)
			tasks[n-2].SetProgress(model.TaskProgress{
				Percent:            50,
				CurrentSeconds:     30,
				TotalSeconds:       60,
				Speed:              "2.0x",
				EstimatedRemaining: "15s",
			})
			_, _ = tasks[n-2].Transition(model.StateRunning)
			st.Bump()
		}
	})
	tt.Frame()

	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "剩余 15s") {
		t.Fatalf("expected ETA display '剩余 15s' in running task row, got: %s", joined)
	}
	if !strings.Contains(joined, "已选 1 项") {
		t.Fatalf("expected multi-select batch strip '已选 1 项', got: %s", joined)
	}
}

func TestBatch1NativeOptimizations(t *testing.T) {
	isolateTestEnv(t)
	var st *AppState
	tt := ui.NewTester(func() {
		st = NewAppState()
		st.ApplyTheme(st.Theme.Get())
		renderShell(st)
	}, 1280, 800)

	// 1. Per-task progress Signal isolation: updating progress must NOT bump global Revision
	st.PostUI(func() {
		st.AddFiles([]string{"/tmp/progress_iso.mp4"})
		tasks := st.Queue.List()
		task := tasks[len(tasks)-1]
		_, _ = task.Transition(model.StateRunning)
		st.Bump()
	})
	tt.Frame()

	revBefore := st.Revision.Peek()
	tasks := st.Queue.List()
	taskID := tasks[len(tasks)-1].ID
	st.PostUI(func() {
		st.UpdateTaskProgress(taskID, model.TaskProgress{
			Percent:            65,
			CurrentSeconds:     39,
			TotalSeconds:       60,
			Speed:              "2.4x",
			EstimatedRemaining: "8s",
		})
	})
	tt.Frame()

	if revAfter := st.Revision.Peek(); revAfter != revBefore {
		t.Fatalf("expected UpdateTaskProgress not to bump global Revision (before=%d, after=%d)", revBefore, revAfter)
	}
	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "65.0%") || !strings.Contains(joined, "剩余 8s") {
		t.Fatalf("expected isolated progress bar to render 65.0%% and ETA 8s, got: %s", joined)
	}

	// 2. Command Config pinned ui.Split preview pane + collapse/expand + native ui.Toast
	if err := tt.Click("命令配置"); err != nil {
		t.Fatalf("click 命令配置 failed: %v", err)
	}
	if !tt.HasText("实时命令与规则校验") {
		t.Fatalf("expected pinned right-side split command inspector on Command Config page")
	}
	if err := tt.Click("收起命令预览"); err != nil {
		t.Fatalf("click 收起命令预览 failed: %v", err)
	}
	if !st.ConfigPreviewHidden.Peek() {
		t.Fatalf("expected ConfigPreviewHidden to be true after collapse")
	}
	if err := tt.Click("展开命令预览"); err != nil {
		t.Fatalf("click 展开命令预览 failed: %v", err)
	}
	if st.ConfigPreviewHidden.Peek() {
		t.Fatalf("expected ConfigPreviewHidden to be false after expand")
	}

	// 3. Global Cmd+K Command Palette opens, filters, and executes actions
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !st.CmdPalette.Open.Peek() {
		t.Fatalf("expected Cmd+K shortcut to open Command Palette")
	}
	tt.Type("remux")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if st.CmdPalette.Open.Peek() {
		t.Fatalf("expected Enter to close Command Palette")
	}
	if st.VideoCodec.Peek() != "copy" || st.AudioCodec.Peek() != "copy" {
		t.Fatalf("expected Remux command from palette to set copy/copy, got %s/%s", st.VideoCodec.Peek(), st.AudioCodec.Peek())
	}
}

func TestBatch2ScaleSearchAndDiagnostics(t *testing.T) {
	isolateTestEnv(t)
	var st *AppState
	tt := ui.NewTester(func() {
		st = NewAppState()
		st.ApplyTheme(st.Theme.Get())
		renderShell(st)
	}, 1280, 800)

	// 1. Vibrancy transparency toggle renders cleanly
	tt.SetVibrancy(true)
	tt.Frame()

	// 2. Virtualized queue list + subset ReorderByIDs preserves filtered-out task positions
	st.PostUI(func() {
		st.AddFiles([]string{"/tmp/b2_1.mp4", "/tmp/b2_2.mp4", "/tmp/b2_3.mp4"})
		tasks := st.Queue.List()
		n := len(tasks)
		// Mark middle task completed so it's outside the pending subset
		_, _ = tasks[n-2].Transition(model.StateRunning)
		_, _ = tasks[n-2].Transition(model.StateCompleted)
		id1, id2, id3 := tasks[n-3].ID, tasks[n-2].ID, tasks[n-1].ID
		// Reorder only the two pending tasks [id3, id1]; id2 must remain in its slot
		if !st.Queue.ReorderByIDs([]string{id3, id1}) {
			t.Errorf("expected ReorderByIDs to return true")
		}
		after := st.Queue.List()
		if after[n-3].ID != id3 || after[n-2].ID != id2 || after[n-1].ID != id1 {
			t.Errorf("unexpected order after subset ReorderByIDs: got [%s, %s, %s], want [%s, %s, %s]", after[n-3].ID, after[n-2].ID, after[n-1].ID, id3, id2, id1)
		}
		// Append logs and open log drawer + FindBar search
		after[n-3].AppendLog("frame=100 fps=60 q=23.0")
		after[n-3].AppendLog("warning: deprecated pixel format")
		after[n-3].AppendLog("muxing overhead: 0.12%")
		st.LogTaskID.Set(id3)
		st.LogFindOpen.Set(true)
		st.LogFindQuery.Set("warning")
		st.Bump()
	})
	tt.Frame()

	joined := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(joined, "b2_3.mp4") || !strings.Contains(joined, "warning: deprecated pixel format") {
		t.Fatalf("expected virtualized queue row and log drawer content, got: %s", joined)
	}

	// 3. Settings Runtime Diagnostics & pprof export
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("click 设置 failed: %v", err)
	}
	if !tt.HasText("运行诊断与性能快照 (pprof)") || !strings.Contains(st.DiagSummary.Peek(), "HeapAlloc") {
		t.Fatalf("expected diagnostics card and HeapAlloc summary, got: %q", st.DiagSummary.Peek())
	}

	var heapPath, goroutinePath string
	st.PostUI(func() {
		heapPath = st.ExportHeapProfile()
		goroutinePath = st.ExportGoroutineProfile()
	})
	tt.Frame()

	for _, p := range []string{heapPath, goroutinePath} {
		if p == "" {
			t.Fatalf("expected non-empty exported profile path")
		}
		info, err := os.Stat(p)
		if err != nil || info.Size() == 0 {
			t.Fatalf("expected non-empty profile file at %s, err=%v", p, err)
		}
		_ = os.Remove(p)
	}
}

func TestBatch3VideoPreviewAndClipRange(t *testing.T) {
	isolateTestEnv(t)

	// 1. Timestamp format & parse round-trip
	if got := FormatClipTimestamp(3661.25); got != "1:01:01.250" {
		t.Fatalf("FormatClipTimestamp(3661.25) = %q, want 1:01:01.250", got)
	}
	if sec, ok := ParseClipTimestamp("0:02:15.500"); !ok || sec != 135.5 {
		t.Fatalf("ParseClipTimestamp(0:02:15.500) = (%v, %v), want (135.5, true)", sec, ok)
	}

	var st *AppState
	tt := ui.NewTester(func() {
		st = NewAppState()
		st.ApplyTheme(st.Theme.Get())
		renderShell(st)
	}, 1280, 800)

	// 2. Seed two queue tasks and verify standalone floating preview modal
	st.PostUI(func() {
		st.AddFiles([]string{"/tmp/batch3_sample.mp4", "/tmp/batch3_second.mp4"})
		tasks := st.Queue.List()
		tasks[0].DurationSeconds = 120.0
		tasks[1].DurationSeconds = 60.0
		st.OpenPreviewModal(tasks[0].FilePath, tasks[0].ID)
	})
	tt.Frame()

	if !st.PreviewModalOpen.Peek() || !tt.HasText("去裁剪此视频") {
		t.Fatalf("expected floating preview dialog to open with Clip button, got: %q", tt.Texts())
	}

	st.PostUI(func() {
		st.ClosePreviewModal()
	})
	tt.Frame()
	if st.PreviewModalOpen.Peek() || st.PreviewModalPath.Peek() != "" {
		t.Fatalf("expected ClosePreviewModal to close dialog and clear path")
	}

	// 3. Clip tab: preview must be collapsed by default, queue-only selector (no external Open Video button)
	st.PostUI(func() {
		st.Page.Set("config")
		st.ConfigTab.Set("clip")
	})
	tt.Frame()

	if st.ClipPreviewExpanded.Peek() {
		t.Fatalf("expected ClipPreviewExpanded to be false by default")
	}
	if !tt.HasText("展开播放器预览") || !tt.HasText("选择队列视频：") {
		t.Fatalf("expected collapsed preview toggle and queue-only selector, got: %q", tt.Texts())
	}
	if tt.HasText("选择视频") {
		t.Fatalf("did not expect external '选择视频' file picker button on Clip tab")
	}

	// 4. Select queued task, expand inline preview, mark In/Out points, and save as per-task custom clip
	tasks := st.Queue.List()
	taskID := tasks[0].ID
	st.PostUI(func() {
		st.SelectClipTargetTask(taskID)
		st.ToggleClipPreview()
		st.SetClipInPoint(10.5)
		st.SetClipOutPoint(45.25)
	})
	tt.Frame()

	if !st.ClipPreviewExpanded.Peek() || !tt.HasText("收起播放器预览") {
		t.Fatalf("expected ToggleClipPreview to expand inline preview")
	}
	if !st.ClipEnabled.Peek() || st.ClipStart.Peek() != "0:00:10.500" || st.ClipEnd.Peek() != "0:00:45.250" {
		t.Fatalf("unexpected cut clip sync: enabled=%v start=%q end=%q", st.ClipEnabled.Peek(), st.ClipStart.Peek(), st.ClipEnd.Peek())
	}

	var saved bool
	st.PostUI(func() {
		saved = st.SaveClipToSelectedTask()
	})
	tt.Frame()
	if !saved || !tasks[0].HasCustomClip || tasks[0].Config.Clip == nil || tasks[0].Config.Clip.StartTime != "0:00:10.500" {
		t.Fatalf("expected SaveClipToSelectedTask to persist independent clip on task 0")
	}
	if tasks[1].HasCustomClip {
		t.Fatalf("expected task 1 not to be affected by task 0 custom clip")
	}

	// Verify Queue page displays the '独立裁剪' badge for task 0
	st.PostUI(func() {
		st.Page.Set("queue")
	})
	tt.Frame()
	if !tt.HasText("独立裁剪") {
		t.Fatalf("expected Queue page to show '独立裁剪' badge for task with custom clip, got: %q", tt.Texts())
	}

	// 5. Verify extract mode computes tail trim duration (120 - 100 = 20s) and ClearTaskCustomClip works
	st.PostUI(func() {
		st.Page.Set("config")
		st.ConfigTab.Set("clip")
		st.ClipMode.Set("extract")
		st.SyncClipRangeToText(5.0, 100.0)
	})
	tt.Frame()
	if st.ClipStart.Peek() != "0:00:05.000" || st.ClipEnd.Peek() != "0:00:20.000" {
		t.Fatalf("unexpected extract clip sync: start=%q end=%q", st.ClipStart.Peek(), st.ClipEnd.Peek())
	}

	st.PostUI(func() {
		st.ClearTaskCustomClip()
		st.ToggleClipPreview()
		st.ClosePreviewVideo()
	})
	tt.Frame()
	if tasks[0].HasCustomClip || tasks[0].Config.Clip != nil {
		t.Fatalf("expected ClearTaskCustomClip to remove custom clip from task 0")
	}
	if st.ClipPreviewExpanded.Peek() || st.PreviewVideoPath.Peek() != "" {
		t.Fatalf("expected preview collapsed and closed cleanly")
	}

	// 6. Per-task independent Transcode/Filter config (Base + Patch): edit task 0 without mutating global codec
	st.PostUI(func() {
		st.VideoCodec.Set("libx264")
		st.EditTaskConfig(taskID)
	})
	tt.Frame()
	if !tt.HasText("保存为此视频独立配置") {
		t.Fatalf("expected per-task config editing banner on Command Config page")
	}

	st.PostUI(func() {
		st.VideoCodec.Set("libx265")
		st.SaveEditingTaskConfig()
	})
	tt.Frame()
	if st.VideoCodec.Peek() != "libx264" {
		t.Fatalf("expected global VideoCodec restored to libx264, got %q", st.VideoCodec.Peek())
	}
	if !tasks[0].HasCustomConfig || tasks[0].Config.Transcode.VideoCodec != "libx265" {
		t.Fatalf("expected task 0 to hold independent libx265 config, got custom=%v codec=%q", tasks[0].HasCustomConfig, tasks[0].Config.Transcode.VideoCodec)
	}
	if !tt.HasText("独立配置") {
		t.Fatalf("expected Queue page to display '独立配置' badge, got: %q", tt.Texts())
	}

	st.PostUI(func() {
		st.ClearTaskCustomConfig(taskID)
	})
	tt.Frame()
	if tasks[0].HasCustomConfig {
		t.Fatalf("expected ClearTaskCustomConfig to reset HasCustomConfig")
	}
}
