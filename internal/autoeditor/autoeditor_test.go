package autoeditor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func boolPtr(b bool) *bool { return &b }

// Ports BE-01 ~ BE-09 from test_backend_phase1_6.py
func TestValidateLocalInput(t *testing.T) {
	if _, err := ValidateLocalInput("https://example.com/video.mp4"); err == nil || !strings.Contains(err.Error(), "URL input is not supported") {
		t.Fatalf("BE-01 failed: %v", err)
	}
	if _, err := ValidateLocalInput("ftp://server/file.mp4"); err == nil || !strings.Contains(err.Error(), "URL input is not supported") {
		t.Fatalf("BE-02 failed: %v", err)
	}
	if _, err := ValidateLocalInput("/nonexistent/path/file.mp4"); err == nil || !strings.Contains(err.Error(), "File not found") {
		t.Fatalf("BE-03 failed: %v", err)
	}

	tmp := t.TempDir()
	for _, bad := range []string{"a.txt", "b.exe"} {
		p := filepath.Join(tmp, bad)
		_ = os.WriteFile(p, []byte("x"), 0o644)
		if _, err := ValidateLocalInput(p); err == nil || !strings.Contains(err.Error(), "Unsupported file format") {
			t.Fatalf("BE-04/05 failed for %s: %v", bad, err)
		}
	}
	for _, good := range []string{"a.mp4", "b.wav", "c.mov", "d.MP4"} {
		p := filepath.Join(tmp, good)
		_ = os.WriteFile(p, []byte("x"), 0o644)
		if got, err := ValidateLocalInput(p); err != nil || got == "" {
			t.Fatalf("BE-06~09 failed for %s: %v", good, err)
		}
	}
}

// Ports BC-01 ~ BC-31 from test_backend_phase1_6.py
func TestBuildCommandAllFlags(t *testing.T) {
	has := func(cmd []string, sub string) bool {
		return strings.Contains(strings.Join(cmd, " "), sub)
	}

	if c := BuildCommand("test.mp4", Params{Edit: "audio", AudioThreshold: "0.04"}, "auto-editor", ""); !has(c, "--edit audio:0.04") || !has(c, "--progress machine") {
		t.Fatalf("BC-01 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{Edit: "motion", MotionThreshold: "0.02"}, "auto-editor", ""); !has(c, "--edit motion:0.02") {
		t.Fatalf("BC-02 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{Margin: "0.3s", Smooth: "0.2s,0.1s"}, "auto-editor", ""); !has(c, "--margin 0.3s") || !has(c, "--smooth 0.2s,0.1s") {
		t.Fatalf("BC-03 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{WhenNormal: "nil"}, "auto-editor", ""); has(c, "--when-normal") {
		t.Fatalf("BC-05 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{WhenNormal: "speed:4"}, "auto-editor", ""); !has(c, "--when-normal speed:4") {
		t.Fatalf("BC-06 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{CutOutRanges: []string{"0,10", "15,20"}, AddInRanges: []string{"5,8"}, SetActionRanges: []string{"10,20:cut"}}, "auto-editor", ""); !has(c, "--cut-out 0,10 --cut-out 15,20") || !has(c, "--add-in 5,8") || !has(c, "--set-action 10,20:cut") {
		t.Fatalf("BC-08~11 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{VN: true, Faststart: boolPtr(false), Fragmented: true}, "auto-editor", ""); !has(c, "-vn") || !has(c, "--no-faststart") || !has(c, "--fragmented") {
		t.Fatalf("BC-12~16 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{Faststart: boolPtr(true)}, "auto-editor", ""); has(c, "--faststart") || has(c, "--no-faststart") {
		t.Fatalf("BC-15 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{PreviewMode: true}, "auto-editor", ""); !has(c, "_preview_output.mp4") {
		t.Fatalf("BC-18 failed: %v", c)
	}
	if c := BuildCommand("test.mp4", Params{
		VideoCodec: "libx264", AudioCodec: "aac", CRF: "23", VideoBitrate: "5M", AudioBitrate: "128k",
		FrameRate: "30", SampleRate: "44100", Resolution: "1920x1080", AudioNormalize: "ebu",
		NoCache: true, Open: true, AudioLayout: "stereo",
	}, "auto-editor", "/out/file.mp4"); !has(c, "--video-codec libx264") || !has(c, "--audio-codec aac") || !has(c, "-crf 23") || !has(c, "-b:v 5M") || !has(c, "-b:a 128k") || !has(c, "--frame-rate 30") || !has(c, "--sample-rate 44100") || !has(c, "--resolution 1920x1080") || !has(c, "--audio-normalize ebu") || !has(c, "--no-cache") || !has(c, "--open") || !has(c, "--audio-layout stereo") || !has(c, "--output /out/file.mp4") {
		t.Fatalf("BC-19~31 failed: %v", c)
	}
}

// Ports PP-01 ~ PP-10 from test_backend_phase1_6.py
func TestParseSegment(t *testing.T) {
	if r := ParseSegment("Video~500~1000~30.0"); r == nil || r.Type != "progress" || r.Progress != 50.0 || r.ETASeconds != 30.0 {
		t.Fatalf("PP-01 failed: %+v", r)
	}
	if r := ParseSegment("foo~bar~200~1000~8"); r == nil || r.Title != "foo~bar" || r.Progress != 20.0 {
		t.Fatalf("PP-03 failed: %+v", r)
	}
	if r := ParseSegment("Video~100~200~10.0\r"); r == nil || r.Type != "progress" {
		t.Fatalf("PP-04 failed: %+v", r)
	}
	if r := ParseSegment(""); r != nil {
		t.Fatalf("PP-06 failed: %+v", r)
	}
	if r := ParseSegment("   "); r != nil {
		t.Fatalf("PP-07 failed: %+v", r)
	}
	if r := ParseSegment("random text"); r == nil || r.Type != "log" || r.Message != "random text" {
		t.Fatalf("PP-08 failed: %+v", r)
	}
	if r := ParseSegment("Video~0~0~0"); r == nil || r.Type != "progress" || r.Progress != 0.0 {
		t.Fatalf("PP-10 failed: %+v", r)
	}
}

// Ports OP-01 ~ OP-08 from test_backend_phase1_6.py
func TestGenerateOutputPath(t *testing.T) {
	tmp := t.TempDir()
	in := filepath.Join(tmp, "demo.mp4")
	_ = os.WriteFile(in, []byte("x"), 0o644)

	out, err := GenerateOutputPath(in, tmp, "abc123def456789", ".mp4")
	if err != nil || filepath.Base(out) != "demo_abc123de.mp4" {
		t.Fatalf("OP-01/07 failed: out=%s err=%v", out, err)
	}
	out2, err := GenerateOutputPath(in, tmp, "task1234", "mkv")
	if err != nil || filepath.Ext(out2) != ".mkv" {
		t.Fatalf("OP-02/08 failed: out=%s err=%v", out2, err)
	}
	if _, err := GenerateOutputPath(in, "/nonexistent/dir/xyz", "task1234", ".mp4"); err == nil {
		t.Fatalf("OP-03 failed: expected error")
	}
	if _, err := GenerateOutputPath("../../../etc/passwd.mp4", tmp, "task1234", ".mp4"); err == nil {
		t.Fatalf("OP-04 failed: expected traversal error")
	}
}
