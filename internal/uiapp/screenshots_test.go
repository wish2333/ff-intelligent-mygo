package uiapp

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"

	"github.com/egoist/mygo/ui"
)

// TestCaptureReadmeScreenshots generates deterministic PNG screenshots of the native MyGo UI
// when CAPTURE_SCREENSHOTS=1 is set. Normal `go test ./...` skips disk writes.
func TestCaptureReadmeScreenshots(t *testing.T) {
	if os.Getenv("CAPTURE_SCREENSHOTS") != "1" {
		t.Skip("set CAPTURE_SCREENSHOTS=1 to regenerate README screenshots")
	}
	isolateTestEnv(t)

	outDir := filepath.Join("..", "..", "docs", "screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir screenshots: %v", err)
	}

	save := func(name string, tt *ui.Tester) {
		t.Helper()
		tt.Advance(6 * time.Second)
		tt.Frame()
		img := tt.Image()
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("encode %s: %v", name, err)
		}
	}

	var st *AppState
	tt := ui.NewTester(func() {
		st = NewAppState()
		st.ApplyTheme("light")
		renderShell(st)
	}, 1280, 800)

	// 1. Task Queue screenshot with rich realistic states
	st.PostUI(func() {
		st.AddFiles([]string{
			"/Users/demo/Videos/interview_4k_raw.mov",
			"/Users/demo/Videos/vlog_tokyo_day1.mp4",
			"/Users/demo/Videos/screen_recording_demo.mkv",
		})
		tasks := st.Queue.List()
		tasks[0].FileSizeBytes = 428 * 1024 * 1024
		tasks[0].DurationSeconds = 185.4
		tasks[0].OutputFileSizeBytes = 142 * 1024 * 1024
		tasks[0].OutputPath = "/Users/demo/Videos/interview_4k_raw_out.mp4"
		_, _ = tasks[0].Transition(model.StateRunning)
		_, _ = tasks[0].Transition(model.StateCompleted)

		tasks[1].FileSizeBytes = 215 * 1024 * 1024
		tasks[1].DurationSeconds = 92.0
		tasks[1].HasCustomClip = true
		tasks[1].Config.Clip = &model.ClipConfig{
			ClipMode:          "cut",
			StartTime:         "0:00:05.000",
			EndTimeOrDuration: "0:01:12.500",
			UseCopyCodec:      true,
		}
		_, _ = tasks[1].Transition(model.StateRunning)
		st.UpdateTaskProgress(tasks[1].ID, model.TaskProgress{
			Percent:            62.5,
			CurrentSeconds:     57.5,
			TotalSeconds:       92.0,
			Speed:              "3.2x",
			FPS:                "96",
			EstimatedRemaining: "11s",
		})

		tasks[2].FileSizeBytes = 94 * 1024 * 1024
		tasks[2].DurationSeconds = 64.0
		tasks[2].HasCustomConfig = true
		st.Bump()
	})
	save("queue.png", tt)

	// 2. Command Config with pinned live FFmpeg inspector
	st.PostUI(func() {
		st.Page.Set("config")
		st.ConfigTab.Set("transcode")
		st.ApplyPreset("builtin-h264-balanced")
	})
	save("config.png", tt)

	// 3. Custom Command & FFprobe Media Inspector (Parsed View)
	st.PostUI(func() {
		st.Page.Set("custom")
		st.ProbePath.Set("/Users/demo/Videos/interview_4k_raw.mov")
		st.ProbeViewMode.Set("parsed")
		st.probeMu.Lock()
		st.probeResult = &ffmpeg.DetailedMediaInfo{
			Summary: ffmpeg.MediaInfo{
				FilePath:        "/Users/demo/Videos/interview_4k_raw.mov",
				FormatName:      "mov,mp4,m4a,3gp,3g2,mj2",
				FormatLongName:  "QuickTime / MOV",
				Encoder:         "Lavf61.7.100",
				DurationSeconds: 185.42,
				SizeBytes:       428 * 1024 * 1024,
				BitRate:         19360000,
			},
			Streams: []ffmpeg.StreamInfo{
				{
					Index:         0,
					CodecType:     "video",
					CodecName:     "hevc",
					CodecLongName: "H.265 / HEVC (High Efficiency Video Coding)",
					CodecTag:      "hvc1",
					Profile:       "Main 10",
					Width:         3840,
					Height:        2160,
					FPS:           "30000/1001",
					PixFmt:        "yuv420p10le",
					ColorSpace:    "bt2020nc",
					BitRate:       18920000,
				},
				{
					Index:         1,
					CodecType:     "audio",
					CodecName:     "aac",
					CodecLongName: "AAC (Advanced Audio Coding)",
					CodecTag:      "mp4a",
					Profile:       "LC",
					SampleRate:    "48000",
					Channels:      2,
					ChannelLayout: "stereo",
					BitRate:       256000,
					Language:      "chi",
				},
				{
					Index:         2,
					CodecType:     "subtitle",
					CodecName:     "mov_text",
					CodecLongName: "3GPP Timed Text subtitle",
					Language:      "chi",
					Title:         "简体中文",
				},
			},
			RawJSON: `{"format": {"format_name": "mov,mp4,m4a,3gp,3g2,mj2"}}`,
		}
		st.probeMu.Unlock()
		st.ProbeRevision.Update(func(v int) int { return v + 1 })
	})
	save("probe.png", tt)

	// 4. Settings page with full environment report & runtime diagnostics
	st.PostUI(func() {
		st.Page.Set("settings")
	})
	save("settings.png", tt)
}
