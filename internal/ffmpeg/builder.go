package ffmpeg

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"ff-intelligent-mygo/internal/model"
)

// ValidationIssue represents a single parameter error or warning.
type ValidationIssue struct {
	Level   string `json:"level"` // "error" | "warning"
	Param   string `json:"param"`
	Message string `json:"message"`
}

// ValidationResult holds all validation errors and warnings.
type ValidationResult struct {
	Errors   []ValidationIssue `json:"errors"`
	Warnings []ValidationIssue `json:"warnings"`
}

// Valid returns true when there are no blocking errors.
func (v ValidationResult) Valid() bool {
	return len(v.Errors) == 0
}

// ValidationContext provides extra context during validation.
type ValidationContext struct {
	PreviewMode bool
}

// BuildResult holds the generated FFmpeg invocation and any non-fatal warnings.
type BuildResult struct {
	Binary      string            `json:"binary"`
	Args        []string          `json:"args"`
	Command     string            `json:"command"`
	OutputPath  string            `json:"output_path"`
	Warnings    []string          `json:"warnings,omitempty"`
	ConcatFiles []string          `json:"concat_files,omitempty"` // populated for ts_concat / concat_protocol
}

var (
	ValidVideoCodecs = map[string]bool{
		"libx264": true, "libx265": true, "libsvtav1": true, "libvpx-vp9": true,
		"av1_nvenc": true, "hevc_nvenc": true, "h264_nvenc": true,
		"h264_amf": true, "hevc_amf": true,
		"h264_qsv": true, "hevc_qsv": true, "av1_qsv": true,
		"h264_videotoolbox": true, "hevc_videotoolbox": true,
		"copy": true, "none": true,
	}
	ValidAudioCodecs = map[string]bool{
		"aac": true, "opus": true, "libopus": true, "flac": true,
		"libmp3lame": true, "alac": true, "copy": true, "none": true,
	}
	ValidRotateOptions = map[string]bool{
		"": true, "none": true, "transpose=1": true, "transpose=2": true, "transpose=3": true,
	}
	ValidWatermarkPositions = map[string]bool{
		"": true, "top-left": true, "top-right": true, "bottom-left": true, "bottom-right": true,
	}
	ValidPresets = map[string]bool{
		"ultrafast": true, "superfast": true, "veryfast": true, "faster": true,
		"fast": true, "medium": true, "slow": true, "slower": true, "veryslow": true,
	}
	ValidQualityModes = map[string]bool{
		"crf": true, "cq": true, "qp": true, "q": true,
	}
	ValidPixelFormats = map[string]bool{
		"yuv420p": true, "yuv420p10le": true, "yuv422p": true, "yuv444p": true,
	}
	ValidAspectModes = map[string]bool{
		"H2V-I": true, "H2V-T": true, "H2V-B": true,
		"V2H-I": true, "V2H-T": true, "V2H-B": true,
	}
	qualityFlagMap = map[string]string{
		"crf": "-crf", "cq": "-cq", "qp": "-qp", "q": "-q:v",
	}
	inputOptions = map[string]bool{
		"-ss": true, "-t": true, "-to": true, "-accurate_seek": true, "-noaccurate_seek": true,
		"-f": true, "-r": true, "-s": true, "-aspect": true, "-bits_per_raw_sample": true,
		"-thread_queue_size": true, "-seek_timestamp": true, "-vsync": true,
		"-dts_delta_threshold": true, "-dts_error_threshold": true,
		"-init_hw_device": true, "-filter_hw_device": true,
		"-re": true, "-loop": true, "-shortest": true,
		"-hwaccel": true, "-hwaccel_device": true, "-hwaccel_output_format": true,
		"-probesize": true, "-analyzeduration": true,
		"-discard": true, "-start_at_zero": true,
	}

	bitrateRe    = regexp.MustCompile(`^\d+[kKMGT]?$`)
	cropRe       = regexp.MustCompile(`^\d+:\d+:\d+:\d+$`)
	resolutionRe = regexp.MustCompile(`^\d+x\d+$`)
	identRe      = regexp.MustCompile(`^[a-zA-Z0-9_.\-]+$`)
)

// ValidateConfigDetailed performs complete single-field and cross-field validation
// matching core/command_builder.py validate_config().
func ValidateConfigDetailed(cfg model.TaskConfig, ctx ValidationContext) ValidationResult {
	var res ValidationResult
	addErr := func(param, msg string) {
		res.Errors = append(res.Errors, ValidationIssue{Level: "error", Param: param, Message: msg})
	}
	addWarn := func(param, msg string) {
		res.Warnings = append(res.Warnings, ValidationIssue{Level: "warning", Param: param, Message: msg})
	}

	tc := cfg.Transcode
	fc := cfg.Filters

	// Transcode validations (custom valid FFmpeg identifiers emit a warning rather than hard-blocking)
	if tc.VideoCodec != "" {
		if !identRe.MatchString(tc.VideoCodec) {
			addErr("video_codec", fmt.Sprintf("Invalid video codec: %s", tc.VideoCodec))
		} else if !ValidVideoCodecs[strings.ToLower(tc.VideoCodec)] {
			addWarn("video_codec", fmt.Sprintf("Custom video codec: %s (ensure your FFmpeg supports it)", tc.VideoCodec))
		}
	}
	if tc.VideoBitrate != "" && !bitrateRe.MatchString(tc.VideoBitrate) {
		addErr("video_bitrate", fmt.Sprintf("Invalid video bitrate format: %s", tc.VideoBitrate))
	}
	if tc.AudioCodec != "" {
		if !identRe.MatchString(tc.AudioCodec) {
			addErr("audio_codec", fmt.Sprintf("Invalid audio codec: %s", tc.AudioCodec))
		} else if !ValidAudioCodecs[strings.ToLower(tc.AudioCodec)] {
			addWarn("audio_codec", fmt.Sprintf("Custom audio codec: %s (ensure your FFmpeg supports it)", tc.AudioCodec))
		}
	}
	if tc.AudioBitrate != "" && !bitrateRe.MatchString(tc.AudioBitrate) {
		addErr("audio_bitrate", fmt.Sprintf("Invalid audio bitrate format: %s", tc.AudioBitrate))
	}
	if tc.AudioBitrate != "" && IsLosslessAudioCodec(tc.AudioCodec) {
		addWarn("audio_bitrate", fmt.Sprintf("无损音频编码 %s 不使用音频码率，将自动忽略 -b:a", tc.AudioCodec))
	}
	if tc.Framerate != "" && strings.EqualFold(tc.VideoCodec, "copy") {
		addWarn("framerate", "Framerate is ignored when video codec is copy")
	}
	if tc.QualityMode != "" {
		if !ValidQualityModes[tc.QualityMode] {
			addErr("quality_mode", fmt.Sprintf("Invalid quality mode: %s (expected crf, cq, qp, or q)", tc.QualityMode))
		} else {
			maxQ := 51
			if tc.QualityMode == "q" {
				maxQ = 100
			}
			if tc.QualityValue < 0 || tc.QualityValue > maxQ {
				addWarn("quality_mode", fmt.Sprintf("Quality value out of range (0-%d): %d", maxQ, tc.QualityValue))
			}
			if spec, ok := GetVideoCodecSpec(tc.VideoCodec); ok && !supportsQualityMode(spec, tc.QualityMode) {
				addErr("quality_mode", fmt.Sprintf("%s 不支持 %s 模式，请改用 %s", tc.VideoCodec, tc.QualityMode, strings.Join(spec.SupportedQualityModes, "/")))
			}
		}
	}
	if tc.QualityMode != "" && tc.VideoBitrate != "" && tc.VideoBitrate != "0" {
		addWarn("video_bitrate", "同时设置了恒定质量与视频码率，建议二选一以避免码控冲突")
	}
	if tc.Preset != "" {
		if !identRe.MatchString(tc.Preset) {
			addErr("preset", fmt.Sprintf("Invalid preset: %s", tc.Preset))
		} else if spec, ok := GetVideoCodecSpec(tc.VideoCodec); ok {
			switch spec.PresetKind {
			case "none":
				addWarn("preset", fmt.Sprintf("%s 不支持 -preset 参数，生成命令时将自动跳过", tc.VideoCodec))
			case "nvenc":
				if !IsValidNVENCPreset(tc.Preset) {
					addErr("preset", fmt.Sprintf("%s 需使用 NVENC 预设 p1-p7（如 p4），不支持 %s", tc.VideoCodec, tc.Preset))
				}
			case "svtav1":
				if !IsValidSVTAV1Preset(tc.Preset) {
					addErr("preset", fmt.Sprintf("%s 需使用数字预设 0-13（推荐 6），不支持 %s", tc.VideoCodec, tc.Preset))
				}
			default:
				if !ValidPresets[tc.Preset] {
					addWarn("preset", fmt.Sprintf("Custom speed preset: %s", tc.Preset))
				}
			}
		} else if !ValidPresets[tc.Preset] {
			addWarn("preset", fmt.Sprintf("Custom speed preset: %s", tc.Preset))
		}
	}
	if tc.PixelFormat != "" {
		if !identRe.MatchString(tc.PixelFormat) {
			addErr("pixel_format", fmt.Sprintf("Invalid pixel format: %s", tc.PixelFormat))
		} else if !ValidPixelFormats[tc.PixelFormat] {
			addWarn("pixel_format", fmt.Sprintf("Custom pixel format: %s", tc.PixelFormat))
		}
	}
	if tc.MaxBitrate != "" && !bitrateRe.MatchString(tc.MaxBitrate) {
		addErr("max_bitrate", fmt.Sprintf("Invalid max bitrate format: %s", tc.MaxBitrate))
	}
	if tc.Bufsize != "" && !bitrateRe.MatchString(tc.Bufsize) {
		addErr("bufsize", fmt.Sprintf("Invalid bufsize format: %s", tc.Bufsize))
	}
	if tc.Resolution != "" && !resolutionRe.MatchString(tc.Resolution) {
		addErr("resolution", fmt.Sprintf("Invalid resolution format (expected WxH): %s", tc.Resolution))
	}

	// Container vs codec compatibility checks
	extLower := strings.ToLower(strings.TrimSpace(tc.OutputExtension))
	vcLower := strings.ToLower(strings.TrimSpace(tc.VideoCodec))
	acLower := strings.ToLower(strings.TrimSpace(tc.AudioCodec))
	switch {
	case extLower == ".webm":
		if vcLower != "" && vcLower != "copy" && vcLower != "none" && !strings.Contains(vcLower, "vp") && !strings.Contains(vcLower, "av1") {
			addErr("output_extension", fmt.Sprintf(".webm 封装仅支持 VP8/VP9/AV1 视频编码，不支持 %s", tc.VideoCodec))
		}
		if acLower != "" && acLower != "copy" && acLower != "none" && !strings.Contains(acLower, "opus") && !strings.Contains(acLower, "vorbis") {
			addErr("output_extension", fmt.Sprintf(".webm 封装仅支持 Opus/Vorbis 音频编码，不支持 %s", tc.AudioCodec))
		}
	case extLower == ".gif":
		if vcLower != "" && vcLower != "gif" && vcLower != "none" {
			addErr("output_extension", fmt.Sprintf(".gif 封装不支持视频编码器 %s，请留空由 FFmpeg 自动处理", tc.VideoCodec))
		}
		if acLower != "" && acLower != "none" {
			addWarn("audio_codec", ".gif 不支持音轨，建议将音频编码器设为 none")
		}
	case IsAudioOnlyExtension(extLower):
		if vcLower != "" && vcLower != "none" {
			addWarn("video_codec", fmt.Sprintf("%s 为纯音频格式，建议将视频编码器设为 none (-vn)", tc.OutputExtension))
		}
	}

	// Filter validations
	if fc.Crop != "" && !cropRe.MatchString(fc.Crop) {
		addErr("crop", fmt.Sprintf("Invalid crop format (expected W:H:X:Y): %s", fc.Crop))
	}
	if fc.Rotate != "" && !ValidRotateOptions[fc.Rotate] {
		addErr("rotate", fmt.Sprintf("Invalid rotate option: %s", fc.Rotate))
	}
	if fc.Speed != "" {
		v, err := strconv.ParseFloat(fc.Speed, 64)
		if err != nil || v <= 0 {
			addErr("speed", "Speed must be a positive number")
		} else if v < 0.25 || v > 4.0 {
			addErr("speed", "Speed must be between 0.25 and 4")
		} else if v < 0.5 || v > 2.0 {
			addWarn("speed", "Speed < 0.5 or > 2.0 may cause audio-video desync")
		}
	}
	if fc.WatermarkPath != "" && !ctx.PreviewMode {
		if _, err := os.Stat(fc.WatermarkPath); err != nil {
			addErr("watermark_path", fmt.Sprintf("Watermark file not found: %s", fc.WatermarkPath))
		} else {
			ext := strings.ToLower(filepath.Ext(fc.WatermarkPath))
			if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".bmp" {
				addErr("watermark_path", "Watermark must be an image file (png, jpg, bmp)")
			}
		}
	}
	if fc.Volume != "" {
		if v, err := strconv.ParseFloat(fc.Volume, 64); err != nil || v <= 0 {
			addErr("volume", "Volume must be a valid positive number")
		}
	}
	if fc.AspectConvert != "" {
		if !ValidAspectModes[fc.AspectConvert] {
			addErr("aspect_convert", fmt.Sprintf("Invalid aspect convert mode: %s", fc.AspectConvert))
		} else if (fc.AspectConvert == "H2V-I" || fc.AspectConvert == "V2H-I") && strings.TrimSpace(fc.BgImagePath) == "" {
			addErr("aspect_convert", "H2V-I and V2H-I modes require a background image")
		}
		if fc.Crop != "" {
			addErr("aspect_convert", "Aspect conversion is mutually exclusive with crop.")
		}
		if fc.Rotate != "" {
			addErr("aspect_convert", "Aspect conversion is mutually exclusive with rotate.")
		}
		if fc.WatermarkPath != "" {
			addErr("aspect_convert", "Aspect conversion is mutually exclusive with watermark.")
		}
	}

	// Cross-field warnings
	hasFilters := fc.Rotate != "" || fc.Crop != "" || fc.WatermarkPath != "" ||
		fc.Volume != "" || fc.Speed != "" || fc.AudioNormalize

	if fc.AudioNormalize && fc.Volume != "" {
		addWarn("audio_normalize", "Audio normalization is enabled, volume adjustment will be ignored.")
	}
	if strings.EqualFold(tc.VideoCodec, "copy") && hasFilters {
		addWarn("video_codec", "Video codec is 'copy' but filters are set. Filters require re-encoding.")
	}
	if strings.EqualFold(tc.AudioCodec, "copy") && fc.Volume != "" {
		addWarn("audio_codec", "Audio codec is 'copy' but volume is set. Volume adjustment requires re-encoding.")
	}
	if strings.EqualFold(tc.AudioCodec, "copy") && fc.AudioNormalize {
		addWarn("audio_codec", "Audio codec is 'copy' but audio normalization is set. Normalization requires re-encoding.")
	}

	// Clip validation
	if cfg.Clip != nil && (cfg.Clip.StartTime != "" || cfg.Clip.EndTimeOrDuration != "") {
		if cfg.Clip.ClipMode == "extract" && cfg.Clip.EndTimeOrDuration == "" {
			addErr("end_time_or_duration", "Tail duration is required for extract mode.")
		}
	}

	// Merge validation
	if cfg.Merge != nil {
		m := cfg.Merge
		if !ctx.PreviewMode && m.IntroPath == "" && m.OutroPath == "" && len(m.FileList) < 2 {
			addErr("file_list", "At least 2 files are required for merge.")
		}
		if m.MergeMode == "filter_complex" && m.TargetResolution == "" {
			addWarn("target_resolution", "filter_complex mode without target resolution may produce inconsistent output.")
		}
	}

	// AvsMix validation
	if cfg.AvsMix != nil {
		av := cfg.AvsMix
		if av.SubtitlePath != "" && av.SubtitleMode != "burn" && av.SubtitleLanguage == "" {
			addWarn("subtitle_language", "Subtitle language code is recommended for proper playback.")
		}
		if av.SubtitlePath != "" && av.SubtitleMode == "burn" && strings.EqualFold(tc.VideoCodec, "copy") {
			addWarn("video_codec", "Video codec is 'copy' but subtitle burn mode requires re-encoding. The copy flag will be overridden.")
		}
	}

	// Merge + AvsMix coexistence
	if cfg.AvsMix != nil && cfg.Merge != nil {
		hasIntroOutro := cfg.Merge.IntroPath != "" || cfg.Merge.OutroPath != ""
		hasConcat := len(cfg.Merge.FileList) >= 2
		if hasConcat {
			addErr("merge", "Multi-file concat and audio/subtitle mixing cannot coexist. Process merge first, then apply audio/subtitle to the result.")
		} else if hasIntroOutro {
			addWarn("avsmix", "Intro/outro wrapping will ignore audio/subtitle settings. The intro/outro pipeline uses its own audio normalization.")
		}
	}

	return res
}

// ValidateConfig returns a flat list of blocking error messages (convenience wrapper).
func ValidateConfig(cfg model.TaskConfig) []string {
	r := ValidateConfigDetailed(cfg, ValidationContext{PreviewMode: true})
	out := make([]string, 0, len(r.Errors))
	for _, e := range r.Errors {
		out = append(out, e.Message)
	}
	return out
}

// BuildOutputPath computes an output file path matching core/command_builder.py build_output_path.
// When outputDir is empty, appends a timestamp suffix next to the source file.
func BuildOutputPath(inputPath string, cfg model.TaskConfig, outputDir, timestamp string) (string, error) {
	ext := cfg.Transcode.OutputExtension
	if cfg.CustomCommand != nil && strings.TrimSpace(cfg.CustomCommand.OutputExtension) != "" {
		ext = cfg.CustomCommand.OutputExtension
	}
	if ext == "" {
		ext = filepath.Ext(inputPath)
	}
	if ext == "" {
		ext = ".mp4"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	base := filepath.Base(inputPath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	// Strip any path separators defensively
	stem = filepath.Base(stem)

	sameDir := strings.TrimSpace(outputDir) == ""
	if sameDir && timestamp == "" {
		timestamp = time.Now().Format("20060102_150405")
	}

	filename := stem + ext
	if sameDir {
		filename = fmt.Sprintf("%s-%s%s", stem, timestamp, ext)
		return filepath.Join(filepath.Dir(inputPath), filename), nil
	}

	absDir, err := filepath.Abs(outputDir)
	if err != nil {
		return "", err
	}
	result := filepath.Join(absDir, filename)
	absRes, err := filepath.Abs(result)
	if err != nil {
		return "", err
	}
	prefix := absDir
	if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		prefix += string(os.PathSeparator)
	}
	if !strings.HasPrefix(absRes, prefix) {
		return "", fmt.Errorf("output path escapes target directory: %s", absRes)
	}
	return absRes, nil
}

// ResolveOutputPath returns explicitOutput if provided, otherwise computes via BuildOutputPath.
func ResolveOutputPath(inputPath, explicitOutput string, cfg model.TaskConfig) string {
	if strings.TrimSpace(explicitOutput) != "" {
		return explicitOutput
	}
	if p, err := BuildOutputPath(inputPath, cfg, cfg.OutputDir, ""); err == nil {
		return p
	}
	ext := cfg.Transcode.OutputExtension
	if ext == "" {
		ext = ".mp4"
	}
	stem := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	return filepath.Join(filepath.Dir(inputPath), stem+"_out"+ext)
}

// BuildCommandWithDuration translates a TaskConfig into FFmpeg arguments with full feature parity.
func BuildCommandWithDuration(ffmpegBin, inputPath, outputPath string, cfg model.TaskConfig, fileDuration float64, previewMode bool) (BuildResult, error) {
	v := ValidateConfigDetailed(cfg, ValidationContext{PreviewMode: previewMode})
	if !v.Valid() {
		msgs := make([]string, 0, len(v.Errors))
		for _, e := range v.Errors {
			msgs = append(msgs, e.Message)
		}
		return BuildResult{}, fmt.Errorf("invalid config: %s", strings.Join(msgs, "; "))
	}

	if ffmpegBin == "" {
		ffmpegBin = "ffmpeg"
	}
	if strings.TrimSpace(inputPath) == "" {
		inputPath = "input.mp4"
	}
	outPath := ResolveOutputPath(inputPath, outputPath, cfg)

	warnings := make([]string, 0, len(v.Warnings))
	for _, w := range v.Warnings {
		warnings = append(warnings, w.Message)
	}

	var args []string
	var concatFiles []string

	// Dispatch order matches core/command_builder.py build_command()
	switch {
	case cfg.CustomCommand != nil && strings.TrimSpace(cfg.CustomCommand.RawArgs) != "":
		args = buildCustomArgs(cfg.CustomCommand, inputPath, outPath)
	case cfg.Merge != nil && (cfg.Merge.IntroPath != "" || cfg.Merge.OutroPath != ""):
		args = buildMergeIntroOutroArgs(cfg, inputPath, outPath)
	case cfg.Merge != nil && len(cfg.Merge.FileList) >= 2:
		args, concatFiles = buildMergeArgs(cfg, outPath)
	case cfg.Clip != nil && (cfg.Clip.StartTime != "" || cfg.Clip.EndTimeOrDuration != "") && cfg.Clip.UseCopyCodec:
		args = buildClipCopyArgs(cfg, inputPath, outPath, fileDuration)
	default:
		args = buildStandardArgs(cfg, inputPath, outPath, fileDuration)
	}

	return BuildResult{
		Binary:      ffmpegBin,
		Args:        args,
		Command:     FormatCommand(ffmpegBin, args),
		OutputPath:  outPath,
		Warnings:    warnings,
		ConcatFiles: concatFiles,
	}, nil
}

// BuildCommand is the convenience wrapper with fileDuration=0 and previewMode=true.
func BuildCommand(ffmpegBin, inputPath, outputPath string, cfg model.TaskConfig) (BuildResult, error) {
	return BuildCommandWithDuration(ffmpegBin, inputPath, outputPath, cfg, 0, true)
}

func buildTranscodeArgs(tc model.TranscodeConfig) []string {
	var args []string
	vcodec := strings.ToLower(tc.VideoCodec)
	acodec := strings.ToLower(tc.AudioCodec)

	if tc.VideoCodec != "" {
		if vcodec == "none" {
			args = append(args, "-vn")
		} else {
			args = append(args, "-c:v", tc.VideoCodec)
		}
	}
	if tc.VideoBitrate != "" && vcodec != "copy" && vcodec != "none" {
		args = append(args, "-b:v", tc.VideoBitrate)
	}
	if tc.AudioCodec != "" {
		if acodec == "none" {
			args = append(args, "-an")
		} else {
			args = append(args, "-c:a", tc.AudioCodec)
		}
	}
	if tc.AudioBitrate != "" && acodec != "copy" && acodec != "none" && !IsLosslessAudioCodec(acodec) {
		args = append(args, "-b:a", tc.AudioBitrate)
	}
	if tc.Framerate != "" && vcodec != "copy" && vcodec != "none" {
		args = append(args, "-r", tc.Framerate)
	}
	if tc.QualityMode != "" && tc.QualityValue > 0 && vcodec != "copy" && vcodec != "none" {
		flagName, ok := qualityFlagMap[tc.QualityMode]
		if !ok {
			flagName = "-" + tc.QualityMode
		}
		args = append(args, flagName, strconv.Itoa(tc.QualityValue))
		// libvpx-vp9 requires -b:v 0 for true CRF mode, otherwise FFmpeg caps bitrate at 200kbps.
		if vcodec == "libvpx-vp9" && tc.QualityMode == "crf" && tc.VideoBitrate == "" {
			args = append(args, "-b:v", "0")
		}
	}
	if tc.Preset != "" && vcodec != "copy" && vcodec != "none" {
		if spec, ok := GetVideoCodecSpec(vcodec); !ok || spec.PresetKind != "none" {
			args = append(args, "-preset", tc.Preset)
		}
	}
	if tc.PixelFormat != "" && vcodec != "copy" && vcodec != "none" {
		args = append(args, "-pix_fmt", tc.PixelFormat)
	}
	if tc.MaxBitrate != "" && vcodec != "copy" && vcodec != "none" {
		buf := tc.Bufsize
		if buf == "" {
			buf = "2M"
		}
		args = append(args, "-maxrate", tc.MaxBitrate, "-bufsize", buf)
	}
	if tc.StripMetadata {
		args = append(args, "-map_metadata", "-1")
	}
	return args
}

type filterItem struct {
	priority int
	vf       []string
	af       []string
}

func buildFilterSegments(tc model.TranscodeConfig, fc model.FilterConfig) (vfSegs, afSegs, extraInputs []string) {
	var items []filterItem
	if fc.Crop != "" {
		items = append(items, filterItem{priority: 5, vf: []string{"crop=" + fc.Crop}})
	}
	if fc.Volume != "" && !fc.AudioNormalize {
		if v, err := strconv.ParseFloat(fc.Volume, 64); err == nil && v > 0 {
			items = append(items, filterItem{priority: 15, af: []string{"volume=" + fc.Volume}})
		}
	}
	if fc.AudioNormalize {
		items = append(items, filterItem{
			priority: 16,
			af:       []string{fmt.Sprintf("loudnorm=I=%d:TP=%d:LRA=%d", fc.TargetLoudness, fc.TruePeak, fc.LRA)},
		})
	}
	if tc.Resolution != "" && resolutionRe.MatchString(tc.Resolution) {
		if tc.NoUpscale {
			parts := strings.Split(tc.Resolution, "x")
			scaleExpr := fmt.Sprintf("scale='min(%s,iw)':'min(%s,ih)':force_original_aspect_ratio=decrease,scale=trunc(iw/2)*2:trunc(ih/2)*2", parts[0], parts[1])
			items = append(items, filterItem{priority: 20, vf: []string{scaleExpr}})
		} else {
			items = append(items, filterItem{priority: 20, vf: []string{"scale=" + strings.ReplaceAll(tc.Resolution, "x", ":")}})
		}
	}
	if fc.Rotate != "" && strings.HasPrefix(fc.Rotate, "transpose=") {
		items = append(items, filterItem{priority: 30, vf: []string{fc.Rotate}})
	}
	if fc.Speed != "" {
		if spd, err := strconv.ParseFloat(fc.Speed, 64); err == nil && spd > 0 {
			items = append(items, filterItem{
				priority: 40,
				vf:       []string{fmt.Sprintf("setpts=%.4f*PTS", 1.0/spd)},
				af:       buildAtempoChain(spd),
			})
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].priority < items[j].priority })
	for _, it := range items {
		vfSegs = append(vfSegs, it.vf...)
		afSegs = append(afSegs, it.af...)
	}

	if fc.WatermarkPath != "" {
		extraInputs = append(extraInputs, "-i", fc.WatermarkPath)
	}
	return vfSegs, afSegs, extraInputs
}

func buildAtempoChain(speed float64) []string {
	if speed == 1.0 {
		return nil
	}
	var out []string
	rem := speed
	for rem < 0.5 {
		out = append(out, "atempo=0.5")
		rem /= 0.5
	}
	for rem > 100.0 {
		out = append(out, "atempo=100.0")
		rem /= 100.0
	}
	out = append(out, fmt.Sprintf("atempo=%.4f", rem))
	return out
}

func buildOverlayExpr(pos string, margin int) string {
	switch pos {
	case "top-left":
		return fmt.Sprintf("overlay=%d:%d", margin, margin)
	case "top-right":
		return fmt.Sprintf("overlay=main_w-overlay_w-%d:%d", margin, margin)
	case "bottom-left":
		return fmt.Sprintf("overlay=%d:main_h-overlay_h-%d", margin, margin)
	default:
		return fmt.Sprintf("overlay=main_w-overlay_w-%d:main_h-overlay_h-%d", margin, margin)
	}
}

func buildAspectConvertFilter(mode, targetRes, bgImagePath string) ([]string, []string) {
	if targetRes == "" {
		return nil, nil
	}
	parts := strings.Split(targetRes, "x")
	if len(parts) != 2 {
		return nil, nil
	}
	w, h := parts[0], parts[1]
	wi, _ := strconv.Atoi(w)
	hi, _ := strconv.Atoi(h)

	var extraInputs []string
	var expr string

	switch mode {
	case "H2V-I":
		extraInputs = []string{"-i", bgImagePath}
		expr = fmt.Sprintf(
			"[1:v]scale=%s:%s,setsar=1,loop=-1:size=2147483647[bg];[0:v]scale=%s:-2,setsar=1[v];[bg][v]overlay=(W-w)/2:(H-h)/2:shortest=1[vout]",
			w, h, w,
		)
	case "H2V-T":
		ratio := float64(wi) / float64(hi)
		expr = fmt.Sprintf(
			"[0:v]split=2[v_main][v_bg];[v_main]scale=%s:-2,setsar=1,pad=%s:%s:(ow-iw)/2:(oh-ih)/2:color=black@0[v_scaled];[v_bg]crop=ih*%.6f:ih,boxblur=10:5,scale=%s:%s[bg_blurred];[bg_blurred][v_scaled]overlay=(W-w)/2:(H-h)/2:shortest=1[vout]",
			w, w, h, ratio, w, h,
		)
	case "H2V-B":
		expr = fmt.Sprintf("[0:v]scale=%s:-2,setsar=1,pad=%s:%s:(ow-iw)/2:(oh-ih)/2:black[vout]", w, w, h)
	case "V2H-I":
		extraInputs = []string{"-i", bgImagePath}
		expr = fmt.Sprintf(
			"[1:v]scale=%s:%s,setsar=1,loop=-1:size=2147483647[bg];[0:v]scale=-2:%s,setsar=1[v];[bg][v]overlay=(W-w)/2:(H-h)/2:shortest=1[vout]",
			w, h, h,
		)
	case "V2H-T":
		ratio := float64(hi) / float64(wi)
		expr = fmt.Sprintf(
			"[0:v]split=2[v_main][v_bg];[v_main]scale=-1:%s,setsar=1,pad=%s:%s:(ow-iw)/2:(oh-ih)/2:color=black@0[v_scaled];[v_bg]crop=iw:iw*%.6f,boxblur=10:5,scale=%s:%s[bg_blurred];[bg_blurred][v_scaled]overlay=(W-w)/2:(H-h)/2:shortest=1[vout]",
			h, w, h, ratio, w, h,
		)
	case "V2H-B":
		expr = fmt.Sprintf("[0:v]scale=-1:%s,setsar=1,pad=%s:%s:(ow-iw)/2:(oh-ih)/2:black[vout]", h, w, h)
	default:
		return nil, nil
	}

	return []string{"-filter_complex", expr, "-map", "[vout]", "-map", "0:a"}, extraInputs
}

func convertTimeToFFmpeg(ts string) string {
	if len(ts) < 9 {
		return ts
	}
	return ts[:7] + "." + ts[8:]
}

func parseTimeToSeconds(ts string) float64 {
	if ts == "" {
		return 0
	}
	parts := strings.Split(ts, ":")
	var h, m int
	var s float64
	if len(parts) > 0 {
		h, _ = strconv.Atoi(parts[0])
	}
	if len(parts) > 1 {
		m, _ = strconv.Atoi(parts[1])
	}
	if len(parts) > 2 {
		s, _ = strconv.ParseFloat(parts[2], 64)
	}
	if len(parts) > 3 {
		ms, _ := strconv.Atoi(parts[3])
		s += float64(ms) / 1000.0
	}
	return float64(h*3600+m*60) + s
}

func buildClipTimeArgs(clip *model.ClipConfig, fileDuration float64) []string {
	if clip == nil {
		return nil
	}
	var args []string
	if clip.StartTime != "" {
		args = append(args, "-ss", convertTimeToFFmpeg(clip.StartTime))
	}
	if clip.EndTimeOrDuration != "" {
		if clip.ClipMode == "extract" || clip.ClipMode == "extract_no_accurate" {
			if fileDuration > 0 {
				endSec := fileDuration - parseTimeToSeconds(clip.EndTimeOrDuration)
				if endSec < 0 {
					endSec = 0
				}
				h := int(endSec) / 3600
				m := (int(endSec) % 3600) / 60
				s := endSec - float64(h*3600+m*60)
				args = append(args, "-to", fmt.Sprintf("%d:%02d:%06.3f", h, m, s))
			}
		} else {
			args = append(args, "-to", convertTimeToFFmpeg(clip.EndTimeOrDuration))
		}
	}
	if (clip.StartTime != "" || clip.EndTimeOrDuration != "") && (clip.ClipMode == "cut" || clip.ClipMode == "extract") {
		args = append(args, "-accurate_seek")
	}
	return args
}

func buildClipCopyArgs(cfg model.TaskConfig, inputPath, outputPath string, fileDuration float64) []string {
	args := []string{"-hide_banner", "-y"}
	args = append(args, buildClipTimeArgs(cfg.Clip, fileDuration)...)
	args = append(args, "-i", inputPath, "-c", "copy", outputPath)
	return args
}

func buildMergeArgs(cfg model.TaskConfig, outputPath string) ([]string, []string) {
	m := cfg.Merge
	if m == nil || len(m.FileList) < 2 {
		return nil, nil
	}
	if m.MergeMode == "concat_protocol" || m.MergeMode == "ts_concat" {
		args := []string{
			"-hide_banner", "-y",
			"-f", "concat", "-safe", "0",
			"-i", "list.txt",
			"-c", "copy",
			outputPath,
		}
		return args, append([]string(nil), m.FileList...)
	}

	return buildFilterComplexConcat(cfg, m.FileList, outputPath), nil
}

func buildMergeIntroOutroArgs(cfg model.TaskConfig, contentFile, outputPath string) []string {
	m := cfg.Merge
	var inputs []string
	if m.IntroPath != "" {
		inputs = append(inputs, m.IntroPath)
	}
	inputs = append(inputs, contentFile)
	if m.OutroPath != "" {
		inputs = append(inputs, m.OutroPath)
	}
	return buildFilterComplexConcat(cfg, inputs, outputPath)
}

func buildFilterComplexConcat(cfg model.TaskConfig, inputs []string, outputPath string) []string {
	m := cfg.Merge
	tc := cfg.Transcode
	res := "1920:1080"
	if m != nil && m.TargetResolution != "" {
		res = strings.ReplaceAll(m.TargetResolution, "x", ":")
	}
	fps := 30
	if m != nil && m.TargetFPS > 0 {
		fps = m.TargetFPS
	}

	n := len(inputs)
	var filterParts []string
	var concatInputs strings.Builder
	for i := 0; i < n; i++ {
		filterParts = append(filterParts, fmt.Sprintf("[%d:v]fps=%d,scale=%s,setsar=1[v%d]", i, fps, res, i))
		filterParts = append(filterParts, fmt.Sprintf("[%d:a]aformat=sample_rates=44100:channel_layouts=stereo[a%d]", i, i))
		fmt.Fprintf(&concatInputs, "[v%d][a%d]", i, i)
	}
	filterParts = append(filterParts, fmt.Sprintf("%sconcat=n=%d:v=1:a=1[vout][aout]", concatInputs.String(), n))

	args := []string{"-hide_banner", "-y"}
	for _, f := range inputs {
		args = append(args, "-i", f)
	}
	args = append(args, "-filter_complex", strings.Join(filterParts, ";"), "-map", "[vout]", "-map", "[aout]")

	if tc.VideoCodec != "" && !strings.EqualFold(tc.VideoCodec, "copy") && !strings.EqualFold(tc.VideoCodec, "none") {
		args = append(args, "-c:v", tc.VideoCodec)
	}
	if tc.AudioCodec != "" && !strings.EqualFold(tc.AudioCodec, "copy") && !strings.EqualFold(tc.AudioCodec, "none") {
		args = append(args, "-c:a", tc.AudioCodec)
	}
	args = append(args, outputPath)
	return args
}

func buildCustomArgs(cc *model.CustomCommandConfig, inputPath, outputPath string) []string {
	inOpts, outOpts := splitInputOutputArgs(strings.TrimSpace(cc.RawArgs))
	args := []string{"-hide_banner", "-y"}
	args = append(args, inOpts...)
	args = append(args, "-i", inputPath)
	args = append(args, outOpts...)
	args = append(args, outputPath)
	return args
}

func splitInputOutputArgs(raw string) (inOpts, outOpts []string) {
	tokens := splitShellArgs(raw)
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if strings.HasPrefix(tok, "-") && inputOptions[tok] {
			inOpts = append(inOpts, tok)
			if i+1 < len(tokens) && !strings.HasPrefix(tokens[i+1], "-") {
				i++
				inOpts = append(inOpts, tokens[i])
			}
		} else {
			outOpts = append(outOpts, tok)
		}
	}
	return inOpts, outOpts
}

// splitShellArgs splits a command string respecting single and double quotes.
func splitShellArgs(s string) []string {
	var args []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false

	for _, r := range s {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && !inSingle {
			escaped = true
			continue
		}
		if r == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if r == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if (r == ' ' || r == '\t' || r == '\n') && !inSingle && !inDouble {
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}

func ffmpegFilterEscapePath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.ReplaceAll(p, "'", `'\''`)
	p = strings.ReplaceAll(p, ":", `\:`)
	return "'" + p + "'"
}

func injectSubtitleBurnFilter(filterArgs *[]string, burnFilter string) {
	fa := *filterArgs
	for i := 0; i < len(fa); i++ {
		if fa[i] == "-vf" && i+1 < len(fa) {
			fa[i+1] = fa[i+1] + "," + burnFilter
			return
		}
		if fa[i] == "-filter_complex" && i+1 < len(fa) {
			fc := fa[i+1]
			if idx := strings.Index(fc, "[tmp]"); idx >= 0 {
				fa[i+1] = fc[:idx] + "," + burnFilter + fc[idx:]
			} else {
				fa[i+1] = strings.Replace(fc, "[0:v]", "[0:v]"+burnFilter+"[vsub];[vsub]", 1)
			}
			return
		}
	}
	*filterArgs = append(fa, "-vf", burnFilter)
}

func removeCopyCodecPair(args []string, flagName string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == flagName && i+1 < len(args) && strings.EqualFold(args[i+1], "copy") {
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out
}

func buildStandardArgs(cfg model.TaskConfig, inputPath, outputPath string, fileDuration float64) []string {
	var clipTimeArgs []string
	if cfg.Clip != nil && (cfg.Clip.StartTime != "" || cfg.Clip.EndTimeOrDuration != "") {
		clipTimeArgs = buildClipTimeArgs(cfg.Clip, fileDuration)
	}

	tc := cfg.Transcode
	fc := cfg.Filters
	transcodeArgs := buildTranscodeArgs(tc)

	// Aspect conversion uses its own filter_complex
	if fc.AspectConvert != "" {
		aspectArgs, aspectInputs := buildAspectConvertFilter(fc.AspectConvert, fc.TargetResolution, fc.BgImagePath)
		args := []string{"-hide_banner", "-y"}
		args = append(args, clipTimeArgs...)
		args = append(args, "-i", inputPath)
		args = append(args, aspectInputs...)
		args = append(args, transcodeArgs...)
		args = append(args, aspectArgs...)
		args = append(args, outputPath)
		return args
	}

	hasFilters := fc.Rotate != "" || fc.Crop != "" || fc.WatermarkPath != "" ||
		fc.Volume != "" || fc.Speed != "" || tc.Resolution != "" || fc.AudioNormalize

	var filterArgs []string
	var extraInputs []string
	vcodec := strings.ToLower(tc.VideoCodec)

	if hasFilters && vcodec != "copy" && vcodec != "none" {
		vfSegs, afSegs, ei := buildFilterSegments(tc, fc)
		extraInputs = ei

		if fc.WatermarkPath != "" {
			overlayExpr := buildOverlayExpr(fc.WatermarkPosition, fc.WatermarkMargin)
			if len(vfSegs) > 0 {
				filterArgs = append(filterArgs, "-filter_complex",
					fmt.Sprintf("[0:v]%s[tmp];[tmp][1:v]%s", strings.Join(vfSegs, ","), overlayExpr))
			} else {
				filterArgs = append(filterArgs, "-filter_complex",
					fmt.Sprintf("[0:v][1:v]%s", overlayExpr))
			}
		} else if len(vfSegs) > 0 {
			filterArgs = append(filterArgs, "-vf", strings.Join(vfSegs, ","))
		}

		if len(afSegs) > 0 {
			filterArgs = append(filterArgs, "-af", strings.Join(afSegs, ","))
		}
	}

	// Audio / Subtitle mixing
	if cfg.AvsMix != nil {
		av := cfg.AvsMix
		var avInputs []string
		var mapDirectives []string

		if av.ExternalAudioPath != "" {
			avInputs = append(avInputs, "-i", av.ExternalAudioPath)
			if av.ReplaceAudio {
				mapDirectives = append(mapDirectives, "-map", "0:v", "-map", "1:a")
			}
		}
		if av.SubtitlePath != "" {
			if av.SubtitleMode == "burn" {
				burn := "subtitles=" + ffmpegFilterEscapePath(av.SubtitlePath)
				injectSubtitleBurnFilter(&filterArgs, burn)
				transcodeArgs = removeCopyCodecPair(transcodeArgs, "-c:v")
			} else {
				avInputs = append(avInputs, "-i", av.SubtitlePath)
				subIdx := 1
				if fc.WatermarkPath != "" {
					subIdx++
				}
				if av.ExternalAudioPath != "" {
					subIdx++
				}
				mapDirectives = append(mapDirectives, "-map", fmt.Sprintf("%d:s", subIdx), "-c:s", "mov_text")
				if av.SubtitleLanguage != "" {
					mapDirectives = append(mapDirectives, "-metadata:s:s:0", "language="+av.SubtitleLanguage)
				}
			}
		}

		args := []string{"-hide_banner", "-y"}
		args = append(args, clipTimeArgs...)
		args = append(args, "-i", inputPath)
		args = append(args, extraInputs...)
		args = append(args, avInputs...)
		args = append(args, transcodeArgs...)
		args = append(args, filterArgs...)
		args = append(args, mapDirectives...)
		args = append(args, outputPath)
		return args
	}

	args := []string{"-hide_banner", "-y"}
	args = append(args, clipTimeArgs...)
	args = append(args, "-i", inputPath)
	args = append(args, extraInputs...)
	args = append(args, transcodeArgs...)
	args = append(args, filterArgs...)
	args = append(args, outputPath)
	return args
}

// FormatCommand renders a human-readable, shell-safe command string.
func FormatCommand(bin string, args []string) string {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, quoteArg(bin))
	for _, a := range args {
		parts = append(parts, quoteArg(a))
	}
	return strings.Join(parts, " ")
}

func quoteArg(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, " \t\"'()[]$&;|<>") {
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return s
}
