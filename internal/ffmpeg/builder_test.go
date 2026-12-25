package ffmpeg

import (
	"strings"
	"testing"

	"ff-intelligent-mygo/internal/model"
)

func TestBuildCommandDefaults(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Transcode.QualityMode = "crf"
	cfg.Transcode.QualityValue = 22
	cfg.Transcode.Preset = "medium"

	res, err := BuildCommand("ffmpeg", "/tmp/demo.mov", "/tmp/demo_out.mp4", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"-i /tmp/demo.mov", "-c:v libx264", "-crf 22", "-preset medium", "-c:a aac", "/tmp/demo_out.mp4"} {
		if !strings.Contains(res.Command, want) {
			t.Fatalf("expected command %q to contain %q", res.Command, want)
		}
	}
}

func TestFilterPriorityAndAtempoChaining(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Transcode.Resolution = "1280x720"
	cfg.Filters.Crop = "1920:1080:0:0"
	cfg.Filters.Rotate = "transpose=1"
	cfg.Filters.Speed = "0.25"
	cfg.Filters.Volume = "1.5"

	res, err := BuildCommand("ffmpeg", "in.mp4", "out.mp4", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	vfWant := "crop=1920:1080:0:0,scale=1280:720,transpose=1,setpts=4.0000*PTS"
	if !strings.Contains(res.Command, vfWant) {
		t.Fatalf("expected -vf chain %q in %q", vfWant, res.Command)
	}
	afWant := "volume=1.5,atempo=0.5,atempo=0.5000"
	if !strings.Contains(res.Command, afWant) {
		t.Fatalf("expected -af chain %q in %q", afWant, res.Command)
	}
}

func TestWatermarkOverlayWithFilters(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Transcode.Resolution = "1920x1080"
	cfg.Filters.WatermarkPath = "/tmp/logo.png"
	cfg.Filters.WatermarkPosition = "top-right"
	cfg.Filters.WatermarkMargin = 20

	res, err := BuildCommand("ffmpeg", "in.mp4", "out.mp4", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Command, "-i /tmp/logo.png") {
		t.Fatalf("expected watermark input in %q", res.Command)
	}
	wantFC := "[0:v]scale=1920:1080[tmp];[tmp][1:v]overlay=main_w-overlay_w-20:20"
	if !strings.Contains(res.Command, wantFC) {
		t.Fatalf("expected filter_complex %q in %q", wantFC, res.Command)
	}
}

func TestAspectConvertSixModes(t *testing.T) {
	modes := []string{"H2V-I", "H2V-T", "H2V-B", "V2H-I", "V2H-T", "V2H-B"}
	for _, mode := range modes {
		cfg := model.DefaultTaskConfig()
		cfg.Filters.AspectConvert = mode
		if strings.HasPrefix(mode, "H") {
			cfg.Filters.TargetResolution = "1080x1920"
		} else {
			cfg.Filters.TargetResolution = "1920x1080"
		}
		if strings.HasSuffix(mode, "-I") {
			cfg.Filters.BgImagePath = "/tmp/bg.png"
		}
		res, err := BuildCommand("ffmpeg", "in.mp4", "out.mp4", cfg)
		if err != nil {
			t.Fatalf("mode %s failed: %v", mode, err)
		}
		if !strings.Contains(res.Command, "-filter_complex") || !strings.Contains(res.Command, "[vout]") {
			t.Fatalf("mode %s missing filter_complex/[vout]: %s", mode, res.Command)
		}
	}
}

func TestAvsMixBurnOverridesCopyAndEscapesPath(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Transcode.VideoCodec = "copy"
	cfg.AvsMix = &model.AudioSubtitleConfig{
		SubtitlePath: `C:\subs\movie:1.srt`,
		SubtitleMode: "burn",
	}

	res, err := BuildCommand("ffmpeg", "in.mp4", "out.mp4", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(res.Command, "-c:v copy") {
		t.Fatalf("expected -c:v copy to be removed in burn mode: %s", res.Command)
	}
	if !strings.Contains(res.Command, `subtitles='C\:/subs/movie\:1.srt'`) {
		t.Fatalf("expected escaped subtitle path in %s", res.Command)
	}
}

func TestAvsMixEmbedWithExternalAudio(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.AvsMix = &model.AudioSubtitleConfig{
		ExternalAudioPath: "/tmp/voice.aac",
		SubtitlePath:      "/tmp/zh.srt",
		SubtitleMode:      "embed",
		SubtitleLanguage:  "chi",
		ReplaceAudio:      true,
	}

	res, err := BuildCommand("ffmpeg", "in.mp4", "out.mp4", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"-map 0:v -map 1:a", "-map 2:s -c:s mov_text", "-metadata:s:s:0 language=chi"} {
		if !strings.Contains(res.Command, want) {
			t.Fatalf("expected %q in %q", want, res.Command)
		}
	}
}

func TestMergeFilterComplexAndIntroOutro(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Merge = &model.MergeConfig{
		MergeMode:        "filter_complex",
		TargetResolution: "1920x1080",
		TargetFPS:        30,
		FileList:         []string{"a.mp4", "b.mp4"},
	}
	res, err := BuildCommand("ffmpeg", "", "merged.mp4", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Command, "concat=n=2:v=1:a=1[vout][aout]") {
		t.Fatalf("unexpected merge filter_complex: %s", res.Command)
	}

	cfg2 := model.DefaultTaskConfig()
	cfg2.Merge = &model.MergeConfig{
		IntroPath:        "intro.mp4",
		OutroPath:        "outro.mp4",
		TargetResolution: "1920x1080",
		TargetFPS:        60,
	}
	res2, err := BuildCommand("ffmpeg", "main.mp4", "wrapped.mp4", cfg2)
	if err != nil {
		t.Fatalf("intro/outro error: %v", err)
	}
	if !strings.Contains(res2.Command, "concat=n=3:v=1:a=1[vout][aout]") {
		t.Fatalf("expected n=3 concat for intro+main+outro: %s", res2.Command)
	}
}

func TestCustomCommandSplitsInputAndOutputOptions(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.CustomCommand = &model.CustomCommandConfig{
		RawArgs:         "-ss 00:00:10 -c:v libx265 -crf 24",
		OutputExtension: ".mkv",
	}
	res, err := BuildCommand("ffmpeg", "in.mp4", "out.mkv", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ssIdx := strings.Index(res.Command, "-ss 00:00:10")
	inIdx := strings.Index(res.Command, "-i in.mp4")
	cvIdx := strings.Index(res.Command, "-c:v libx265")
	if !(ssIdx >= 0 && ssIdx < inIdx && inIdx < cvIdx) {
		t.Fatalf("expected -ss before -i and -c:v after -i: %s", res.Command)
	}
}

func TestValidateMutuallyExclusiveFilters(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Filters.Rotate = "transpose=1"
	cfg.Filters.AspectConvert = "H2V-B"

	if errs := ValidateConfig(cfg); len(errs) == 0 {
		t.Fatalf("expected validation error when rotate and aspect_convert are both set")
	}
}

func TestClipExtractUsesFileDuration(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Clip = &model.ClipConfig{
		ClipMode:          "extract",
		StartTime:         "0:00:05.000",
		EndTimeOrDuration: "0:00:10.000",
		UseCopyCodec:      true,
	}
	res, err := BuildCommandWithDuration("ffmpeg", "in.mp4", "out.mp4", cfg, 100.0, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Command, "-ss 0:00:05.000") || !strings.Contains(res.Command, "-to 0:01:30.000") || !strings.Contains(res.Command, "-accurate_seek") {
		t.Fatalf("unexpected clip extract args: %s", res.Command)
	}
}

func TestStripMetadataNoUpscaleAndCustomCodecWarning(t *testing.T) {
	cfg := model.DefaultTaskConfig()
	cfg.Transcode.VideoCodec = "prores_ks"
	cfg.Transcode.Resolution = "1280x720"
	cfg.Transcode.NoUpscale = true
	cfg.Transcode.StripMetadata = true

	res, err := BuildCommand("ffmpeg", "in.mov", "out.mov", cfg)
	if err != nil {
		t.Fatalf("expected custom codec to warn rather than block: %v", err)
	}
	if len(res.Warnings) == 0 {
		t.Fatalf("expected non-blocking warning for custom codec prores_ks")
	}
	if !strings.Contains(res.Command, "-map_metadata -1") {
		t.Fatalf("expected -map_metadata -1 in %s", res.Command)
	}
	if !strings.Contains(res.Command, "min(1280,iw)") || !strings.Contains(res.Command, "min(720,ih)") {
		t.Fatalf("expected no-upscale scale filter in %s", res.Command)
	}
}

func TestConflictGuardsLosslessAudioCodecPresetAndVP9(t *testing.T) {
	// 1. Lossless FLAC skips -b:a and emits warning
	cfg := model.DefaultTaskConfig()
	cfg.Transcode.AudioCodec = "flac"
	cfg.Transcode.AudioBitrate = "320k"
	res, err := BuildCommand("ffmpeg", "in.mp4", "out.mkv", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(res.Command, "-b:a") {
		t.Fatalf("expected -b:a to be skipped for lossless flac, got: %s", res.Command)
	}
	if len(res.Warnings) == 0 {
		t.Fatalf("expected warning when AudioBitrate is set with lossless flac")
	}

	// 2. VideoToolbox rejects -crf (must use -q:v) and skips -preset
	cfgVT := model.DefaultTaskConfig()
	cfgVT.Transcode.VideoCodec = "h264_videotoolbox"
	cfgVT.Transcode.QualityMode = "crf"
	cfgVT.Transcode.QualityValue = 23
	if errs := ValidateConfig(cfgVT); len(errs) == 0 {
		t.Fatalf("expected error for crf with h264_videotoolbox")
	}
	cfgVT.Transcode.QualityMode = "q"
	cfgVT.Transcode.QualityValue = 65
	cfgVT.Transcode.Preset = "medium"
	resVT, err := BuildCommand("ffmpeg", "in.mp4", "out.mp4", cfgVT)
	if err != nil {
		t.Fatalf("unexpected videotoolbox error: %v", err)
	}
	if strings.Contains(resVT.Command, "-preset") {
		t.Fatalf("expected -preset to be skipped for h264_videotoolbox, got: %s", resVT.Command)
	}

	// 3. libvpx-vp9 CRF auto-emits -b:v 0
	cfgVP9 := model.DefaultTaskConfig()
	cfgVP9.Transcode.VideoCodec = "libvpx-vp9"
	cfgVP9.Transcode.AudioCodec = "libopus"
	cfgVP9.Transcode.OutputExtension = ".webm"
	cfgVP9.Transcode.QualityMode = "crf"
	cfgVP9.Transcode.QualityValue = 30
	resVP9, err := BuildCommand("ffmpeg", "in.mp4", "out.webm", cfgVP9)
	if err != nil {
		t.Fatalf("unexpected vp9 error: %v", err)
	}
	if !strings.Contains(resVP9.Command, "-crf 30 -b:v 0") {
		t.Fatalf("expected -crf 30 -b:v 0 for libvpx-vp9, got: %s", resVP9.Command)
	}

	// 4. .webm rejects libx264
	cfgBadWebm := model.DefaultTaskConfig()
	cfgBadWebm.Transcode.OutputExtension = ".webm"
	if errs := ValidateConfig(cfgBadWebm); len(errs) == 0 {
		t.Fatalf("expected error for libx264 in .webm container")
	}
}
