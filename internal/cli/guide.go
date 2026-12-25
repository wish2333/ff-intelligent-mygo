package cli

// GuideDocument is the self-describing playbook returned by `ff-intelligent guide`.
type GuideDocument struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Summary     string            `json:"summary"`
	ExitCodes   map[string]string `json:"exit_codes"`
	Workflow    []string          `json:"recommended_agent_workflow"`
	Commands    []CommandGuide    `json:"commands"`
	Conventions []string          `json:"conventions"`
}

// CommandGuide documents a single subcommand for both humans and AI Agents.
type CommandGuide struct {
	Name        string   `json:"name"`
	Usage       string   `json:"usage"`
	Description string   `json:"description"`
	Examples    []string `json:"examples"`
}

// BuildGuide returns the authoritative Agent CLI guide.
func BuildGuide(version string) GuideDocument {
	return GuideDocument{
		Name:    "ff-intelligent",
		Version: version,
		Summary: "Dual-mode FFmpeg & auto-editor desktop + Agent CLI tool built with Go + MyGo Native UI. Subcommands run headless without starting GUI.",
		ExitCodes: map[string]string{
			"0": "Success",
			"1": "Runtime or FFmpeg/auto-editor execution failure",
			"2": "Invalid CLI flags, missing required arguments, or config validation error",
			"3": "Missing external dependency (ffmpeg / ffprobe / auto-editor not found)",
		},
		Workflow: []string{
			"1. Run `ff-intelligent doctor --json` to verify ffmpeg/ffprobe/auto-editor paths and hardware encoders.",
			"2. Run `ff-intelligent probe <input> --json` to inspect source resolution, codecs, and duration.",
			"3. Run `ff-intelligent preset list --json` or `ff-intelligent schema` to inspect valid config fields and presets.",
			"4. Preview first with `build --json` or `run|merge|avsmix|auto-cut --dry-run --json` to validate rules and inspect exact argv.",
			"5. Execute without `--dry-run` and inspect `{ok, data.output_path, data.output_file_size_bytes, data.elapsed_ms}`.",
		},
		Commands: []CommandGuide{
			{
				Name:        "guide",
				Usage:       "ff-intelligent guide [--json]",
				Description: "Print this Agent-oriented usage guide, exit codes, and recommended workflow.",
				Examples:    []string{"ff-intelligent guide --json"},
			},
			{
				Name:        "schema",
				Usage:       "ff-intelligent schema",
				Description: "Emit machine-readable JSON Schema for TaskConfig, filters, merge, avsmix, and clip.",
				Examples:    []string{"ff-intelligent schema"},
			},
			{
				Name:        "doctor",
				Usage:       "ff-intelligent doctor [--json]",
				Description: "Check ffmpeg, ffprobe, auto-editor availability and detect GPU hardware encoders.",
				Examples:    []string{"ff-intelligent doctor --json"},
			},
			{
				Name:        "probe",
				Usage:       "ff-intelligent probe <file> [--json]",
				Description: "Inspect media file metadata (duration, resolution, codecs, bitrate) via ffprobe.",
				Examples:    []string{"ff-intelligent probe ./sample.mov --json"},
			},
			{
				Name:        "build",
				Usage:       "ff-intelligent build -i <input> [-o <output>] [--preset <id>] [--config <file.json>] [--vcodec <c>] [--acodec <c>] [--crf <n>] [--speed-preset <p>] [--resolution <WxH>] [--crop <W:H:X:Y>] [--rotate <transpose=1|2|3>] [--speed <n>] [--volume <n>] [--normalize] [--watermark <img.png>] [--watermark-pos <pos>] [--aspect <H2V-I|H2V-T|H2V-B|V2H-I|V2H-T|V2H-B>] [--bg-image <img.png>] [--start <ts>] [--end <ts>] [--copy] [--custom-args <raw>] [--json]",
				Description: "Validate parameters and build exact FFmpeg argv without executing.",
				Examples: []string{
					"ff-intelligent build -i input.mov --preset builtin-h264-balanced --json",
					"ff-intelligent build -i input.mp4 --aspect H2V-T --resolution 1080x1920 --json",
				},
			},
			{
				Name:        "run",
				Usage:       "ff-intelligent run -i <input> [-o <output>] [same flags as build] [--dry-run] [--json]",
				Description: "Execute FFmpeg with validated parameters and return structured execution results.",
				Examples: []string{
					"ff-intelligent run -i input.mov --vcodec libx264 --crf 22 --dry-run --json",
					"ff-intelligent run -i input.mov -o out.mp4 --preset builtin-h264-balanced --json",
				},
			},
			{
				Name:        "merge",
				Usage:       "ff-intelligent merge --files <a.mp4,b.mp4,...> [-o <out.mp4>] [--mode ts_concat|filter_complex] [--resolution 1920x1080] [--fps 30] [--intro <in.mp4>] [--outro <out.mp4>] [-i <content.mp4>] [--dry-run] [--json]",
				Description: "Concatenate multiple videos or wrap a video with intro/outro.",
				Examples: []string{
					"ff-intelligent merge --files a.mp4,b.mp4 --mode filter_complex -o merged.mp4 --dry-run --json",
					"ff-intelligent merge -i main.mp4 --intro intro.mp4 --outro outro.mp4 -o wrapped.mp4 --dry-run --json",
				},
			},
			{
				Name:        "avsmix",
				Usage:       "ff-intelligent avsmix -i <video.mp4> [-o <out.mp4>] [--audio <track.aac>] [--replace-audio=true|false] [--subtitle <sub.srt>] [--sub-mode embed|burn] [--sub-lang <chi|eng>] [--dry-run] [--json]",
				Description: "Mix external audio tracks and embed or burn subtitles into video.",
				Examples: []string{
					"ff-intelligent avsmix -i video.mp4 --subtitle zh.srt --sub-mode burn -o out.mp4 --dry-run --json",
				},
			},
			{
				Name:        "auto-cut",
				Usage:       "ff-intelligent auto-cut -i <video.mp4> [-o <out.mp4>] [--edit audio|motion] [--threshold 0.04] [--margin 0.3s] [--when-silent cut] [--when-normal nil] [--vcodec <c>] [--dry-run] [--json]",
				Description: "Run auto-editor silence/motion cutting with machine-progress tracking.",
				Examples: []string{
					"ff-intelligent auto-cut -i talk.mp4 --edit audio --threshold 0.04 --margin 0.3s --dry-run --json",
				},
			},
			{
				Name:        "preset",
				Usage:       "ff-intelligent preset <list|show> [id] [--json]",
				Description: "List built-in and user-saved presets, or inspect a preset's full TaskConfig.",
				Examples: []string{
					"ff-intelligent preset list --json",
					"ff-intelligent preset show builtin-h264-balanced --json",
				},
			},
			{
				Name:        "gui",
				Usage:       "ff-intelligent [gui]",
				Description: "Launch the MyGo Native UI desktop application.",
				Examples:    []string{"ff-intelligent", "ff-intelligent gui"},
			},
		},
		Conventions: []string{
			"Always pass `--json` in automated Agent pipelines for stable envelope `{ok, command, data, error, hints}`.",
			"Both CLI and Native UI share the exact same `internal/ffmpeg` and `internal/autoeditor` engines.",
			"Use `--dry-run` before long transcodes so the Agent can verify output paths, filters, and codecs safely.",
		},
	}
}

// TaskConfigSchema returns a concise machine-readable JSON Schema for TaskConfig.
func TaskConfigSchema() map[string]any {
	return map[string]any{
		"$schema":     "https://json-schema.org/draft/2020-12/schema",
		"title":       "FFIntelligentTaskConfig",
		"type":        "object",
		"description": "Shared TaskConfig accepted by `--config <file.json>` and stored in presets.",
		"properties": map[string]any{
			"output_dir": map[string]any{"type": "string", "description": "Optional output directory; defaults to input file directory."},
			"transcode": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"video_codec":      map[string]any{"type": "string", "default": "libx264", "examples": []string{"libx264", "libx265", "libsvtav1", "h264_videotoolbox", "hevc_videotoolbox", "h264_nvenc", "copy", "none"}},
					"audio_codec":      map[string]any{"type": "string", "default": "aac", "examples": []string{"aac", "opus", "flac", "libmp3lame", "alac", "copy", "none"}},
					"quality_mode":     map[string]any{"type": "string", "enum": []string{"", "crf", "cq", "qp", "q"}},
					"quality_value":    map[string]any{"type": "integer", "minimum": 0, "maximum": 100},
					"preset":           map[string]any{"type": "string", "enum": []string{"", "ultrafast", "superfast", "veryfast", "faster", "fast", "medium", "slow", "slower", "veryslow"}},
					"resolution":       map[string]any{"type": "string", "pattern": `^\d+x\d+$`},
					"framerate":        map[string]any{"type": "string"},
					"video_bitrate":    map[string]any{"type": "string"},
					"audio_bitrate":    map[string]any{"type": "string"},
					"pixel_format":     map[string]any{"type": "string", "enum": []string{"", "yuv420p", "yuv420p10le", "yuv422p", "yuv444p"}},
					"output_extension": map[string]any{"type": "string", "default": ".mp4"},
				},
			},
			"filters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"rotate":             map[string]any{"type": "string", "enum": []string{"", "transpose=1", "transpose=2", "transpose=3"}},
					"crop":               map[string]any{"type": "string", "pattern": `^\d+:\d+:\d+:\d+$`},
					"speed":              map[string]any{"type": "string", "description": "0.25 to 4.0"},
					"volume":             map[string]any{"type": "string", "description": "Positive multiplier; ignored when audio_normalize=true"},
					"audio_normalize":    map[string]any{"type": "boolean"},
					"target_loudness":    map[string]any{"type": "integer", "default": -16},
					"true_peak":          map[string]any{"type": "integer", "default": -1},
					"lra":                map[string]any{"type": "integer", "default": 11},
					"aspect_convert":     map[string]any{"type": "string", "enum": []string{"", "H2V-I", "H2V-T", "H2V-B", "V2H-I", "V2H-T", "V2H-B"}},
					"target_resolution":  map[string]any{"type": "string"},
					"bg_image_path":      map[string]any{"type": "string"},
					"watermark_path":     map[string]any{"type": "string"},
					"watermark_position": map[string]any{"type": "string", "enum": []string{"top-left", "top-right", "bottom-left", "bottom-right"}},
					"watermark_margin":   map[string]any{"type": "integer", "default": 10},
				},
			},
			"clip": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"clip_mode":            map[string]any{"type": "string", "enum": []string{"extract", "extract_no_accurate", "cut"}},
					"start_time":           map[string]any{"type": "string"},
					"end_time_or_duration": map[string]any{"type": "string"},
					"use_copy_codec":       map[string]any{"type": "boolean", "default": true},
				},
			},
			"merge": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"merge_mode":        map[string]any{"type": "string", "enum": []string{"ts_concat", "concat_protocol", "filter_complex"}},
					"target_resolution": map[string]any{"type": "string", "default": "1920x1080"},
					"target_fps":        map[string]any{"type": "integer", "default": 30},
					"file_list":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"intro_path":        map[string]any{"type": "string"},
					"outro_path":        map[string]any{"type": "string"},
				},
			},
			"avsmix": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"external_audio_path": map[string]any{"type": "string"},
					"subtitle_path":       map[string]any{"type": "string"},
					"subtitle_language":   map[string]any{"type": "string"},
					"subtitle_mode":       map[string]any{"type": "string", "enum": []string{"embed", "burn"}},
					"replace_audio":       map[string]any{"type": "boolean", "default": true},
				},
			},
			"custom_command": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"raw_args":         map[string]any{"type": "string"},
					"output_extension": map[string]any{"type": "string", "default": ".mp4"},
				},
			},
		},
	}
}
