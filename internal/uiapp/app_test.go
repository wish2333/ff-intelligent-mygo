package uiapp

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRootViewAllSevenPagesNavigation(t *testing.T) {
	tt := ui.NewTester(RootView, 1180, 760)

	if !tt.HasText("FF Intelligent") || !tt.HasText("任务队列") {
		t.Fatalf("expected sidebar and queue page on startup, got: %q", tt.Texts())
	}

	// 1. Command Config + 3 sub-tabs
	if err := tt.Click("命令配置"); err != nil {
		t.Fatalf("click 命令配置 failed: %v", err)
	}
	if !tt.HasText("编码与质量参数") {
		t.Fatalf("expected transcode tab on Command Config page, got: %q", tt.Texts())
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
	if !tt.HasText("启用视频裁剪") {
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

func TestImportFilesAndMergeReorder(t *testing.T) {
	var st *AppState
	tt := ui.NewTester(func() {
		st = NewAppState()
		st.ApplyTheme(st.Theme.Get())
		renderShell(st)
	}, 1180, 760)

	// Simulate importing files from a background goroutine via PostUI (exact path used by native Dialog.Open)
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
