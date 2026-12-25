package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"ff-intelligent-mygo/internal/autoeditor"
	"ff-intelligent-mygo/internal/config"
	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/preset"
	"ff-intelligent-mygo/internal/runner"
)

const AppVersion = "0.2.0-alpha"

// Exit codes contract for AI Agents and scripts.
const (
	ExitOK         = 0
	ExitRuntime    = 1
	ExitInvalidArg = 2
	ExitMissingDep = 3
)

// Envelope is the uniform JSON response wrapper when --json is enabled.
type Envelope struct {
	OK      bool     `json:"ok"`
	Command string   `json:"command"`
	Data    any      `json:"data,omitempty"`
	Error   string   `json:"error,omitempty"`
	Hints   []string `json:"hints,omitempty"`
}

// ShouldLaunchGUI returns true when the user passed no args, explicitly asked for `gui`,
// or when launched from macOS Finder/LaunchServices (which may pass a `-psn_...` argument).
func ShouldLaunchGUI(args []string) bool {
	if len(args) == 0 {
		return true
	}
	return args[0] == "gui" || strings.HasPrefix(args[0], "-psn_")
}

// Run dispatches headless CLI subcommands and returns a deterministic exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return ExitOK
	}
	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "-h", "--help", "help":
		printTopHelp(stdout)
		return ExitOK
	case "-v", "--version", "version":
		fmt.Fprintf(stdout, "ff-intelligent %s\n", AppVersion)
		return ExitOK
	case "guide":
		return runGuide(rest, stdout, stderr)
	case "schema":
		return runSchema(rest, stdout, stderr)
	case "doctor":
		return runDoctor(ctx, rest, stdout, stderr)
	case "probe":
		return runProbe(ctx, rest, stdout, stderr)
	case "build":
		return runBuildOrExec(ctx, "build", rest, true, stdout, stderr)
	case "run":
		return runBuildOrExec(ctx, "run", rest, false, stdout, stderr)
	case "merge":
		return runMerge(ctx, rest, stdout, stderr)
	case "avsmix":
		return runAvsMix(ctx, rest, stdout, stderr)
	case "auto-cut":
		return runAutoCut(ctx, rest, stdout, stderr)
	case "preset":
		return runPreset(rest, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command: %s\nRun `ff-intelligent guide --json` for Agent-friendly usage.\n", cmd)
		return ExitInvalidArg
	}
}

func printTopHelp(w io.Writer) {
	fmt.Fprintf(w, `ff-intelligent %s — FFmpeg Native UI & Agent-Ready CLI

Usage:
  ff-intelligent                  Launch MyGo Native UI
  ff-intelligent gui              Launch MyGo Native UI
  ff-intelligent <command> [flags]

Commands:
  guide       Print Agent playbook, exit codes, and recommended workflow
  schema      Emit JSON Schema for TaskConfig, filters, merge, avsmix, and clip
  doctor      Check ffmpeg, ffprobe, auto-editor and hardware encoders
  probe       Inspect media file metadata via ffprobe
  build       Validate config and preview FFmpeg command (no execution)
  run         Execute FFmpeg transcode/filter/clip/custom task (supports --dry-run)
  merge       Concatenate multiple videos or wrap with intro/outro
  avsmix      Mix external audio tracks and embed/burn subtitles
  auto-cut    Run auto-editor silence/motion cutting
  preset      List or inspect built-in and saved presets

For AI Agents:
  Start with: ff-intelligent guide --json
  Then run:   ff-intelligent doctor --json
`, AppVersion)
}

func writeJSON(w io.Writer, env Envelope) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(env)
}

func emitError(asJSON bool, cmdName, msg string, hints []string, stdout, stderr io.Writer, code int) int {
	if asJSON {
		writeJSON(stdout, Envelope{OK: false, Command: cmdName, Error: msg, Hints: hints})
	} else {
		fmt.Fprintln(stderr, msg)
	}
	return code
}

func runGuide(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("guide", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "output JSON envelope")
	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}
	doc := BuildGuide(AppVersion)
	if *asJSON {
		writeJSON(stdout, Envelope{OK: true, Command: "guide", Data: doc})
		return ExitOK
	}
	fmt.Fprintf(stdout, "%s (%s)\n%s\n\nRecommended Agent Workflow:\n", doc.Name, doc.Version, doc.Summary)
	for _, step := range doc.Workflow {
		fmt.Fprintln(stdout, " ", step)
	}
	fmt.Fprintln(stdout, "\nCommands:")
	for _, c := range doc.Commands {
		fmt.Fprintf(stdout, "  %-10s %s\n             %s\n", c.Name, c.Usage, c.Description)
	}
	fmt.Fprintln(stdout, "\nExit Codes: 0=ok, 1=runtime_error, 2=invalid_arg, 3=missing_dependency")
	return ExitOK
}

func runSchema(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("schema", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(TaskConfigSchema())
	return ExitOK
}

func runDoctor(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "output JSON envelope")
	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}
	settings, _ := config.Load()
	report := ffmpeg.Doctor(ctx, settings.FFmpegPath, settings.FFprobePath, settings.AutoEditorPath)
	code := ExitOK
	if !report.Ready {
		code = ExitMissingDep
	}
	if *asJSON {
		var hints []string
		if !report.FFmpeg.Found {
			hints = append(hints, "Install FFmpeg (e.g. `brew install ffmpeg`) or set ffmpeg_path in settings.json.")
		}
		writeJSON(stdout, Envelope{OK: report.Ready, Command: "doctor", Data: report, Hints: hints})
		return code
	}
	fmt.Fprintf(stdout, "OS/Arch:     %s/%s\n", report.OS, report.Arch)
	fmt.Fprintf(stdout, "FFmpeg:      found=%v path=%s version=%s\n", report.FFmpeg.Found, report.FFmpeg.Path, report.FFmpeg.Version)
	fmt.Fprintf(stdout, "FFprobe:     found=%v path=%s version=%s\n", report.FFprobe.Found, report.FFprobe.Path, report.FFprobe.Version)
	fmt.Fprintf(stdout, "Auto-Editor: found=%v path=%s version=%s\n", report.AutoEditor.Found, report.AutoEditor.Path, report.AutoEditor.Version)
	fmt.Fprintf(stdout, "HW Encoders: %s\n", strings.Join(report.HWEncoders, ", "))
	return code
}

func runProbe(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "output JSON envelope")
	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}
	if fs.NArg() < 1 {
		return emitError(*asJSON, "probe", "probe requires a media file path: ff-intelligent probe <file> [--json]", nil, stdout, stderr, ExitInvalidArg)
	}
	settings, _ := config.Load()
	fpPath, _ := ffmpeg.ResolveBinary("ffprobe", settings.FFprobePath)
	if fpPath == "" {
		return emitError(*asJSON, "probe", "ffprobe binary not found", []string{"Run `ff-intelligent doctor --json` to inspect binary paths."}, stdout, stderr, ExitMissingDep)
	}
	info, err := ffmpeg.Probe(ctx, fpPath, fs.Arg(0))
	if err != nil {
		return emitError(*asJSON, "probe", err.Error(), nil, stdout, stderr, ExitRuntime)
	}
	if *asJSON {
		writeJSON(stdout, Envelope{OK: true, Command: "probe", Data: info})
		return ExitOK
	}
	fmt.Fprintf(stdout, "File:       %s\nFormat:     %s\nDuration:   %.2fs\nVideo:      %s %dx%d (%s fps)\nAudio:      %s %sHz %dch\n",
		info.FilePath, info.FormatName, info.DurationSeconds,
		info.VideoCodec, info.Width, info.Height, info.FPS,
		info.AudioCodec, info.SampleRate, info.Channels,
	)
	return ExitOK
}

func executeOrPreviewFFmpeg(ctx context.Context, cmdName, inputPath, outputPath string, cfg model.TaskConfig, dryRun, asJSON bool, stdout, stderr io.Writer) int {
	settings, _ := config.Load()
	ffBin, _ := ffmpeg.ResolveBinary("ffmpeg", settings.FFmpegPath)
	if !dryRun && ffBin == "" {
		return emitError(asJSON, cmdName, "ffmpeg binary not found", []string{"Run `ff-intelligent doctor --json` to check installation."}, stdout, stderr, ExitMissingDep)
	}

	var totalSec float64
	if !dryRun && inputPath != "" {
		if fpBin, _ := ffmpeg.ResolveBinary("ffprobe", settings.FFprobePath); fpBin != "" {
			if info, err := ffmpeg.Probe(ctx, fpBin, inputPath); err == nil {
				totalSec = info.DurationSeconds
			}
		}
	}

	buildRes, err := ffmpeg.BuildCommandWithDuration(ffBin, inputPath, outputPath, cfg, totalSec, dryRun)
	if err != nil {
		return emitError(asJSON, cmdName, err.Error(), []string{"Run `ff-intelligent schema` to inspect valid parameter combinations."}, stdout, stderr, ExitInvalidArg)
	}

	if dryRun {
		if asJSON {
			writeJSON(stdout, Envelope{
				OK:      true,
				Command: cmdName,
				Data:    buildRes,
				Hints:   []string{"Pass the same flags without `--dry-run` (or use `run`/`merge`/`avsmix`) to execute."},
			})
		} else {
			fmt.Fprintln(stdout, buildRes.Command)
		}
		return ExitOK
	}

	runRes, err := runner.RunSingle(ctx, buildRes, totalSec, nil)
	if err != nil {
		if asJSON {
			writeJSON(stdout, Envelope{OK: false, Command: cmdName, Data: runRes, Error: err.Error()})
		} else {
			fmt.Fprintf(stderr, "Execution failed: %v\n", err)
		}
		return ExitRuntime
	}

	if asJSON {
		writeJSON(stdout, Envelope{OK: true, Command: cmdName, Data: runRes})
	} else {
		fmt.Fprintf(stdout, "Done: %s (%d bytes in %dms)\n", runRes.OutputPath, runRes.OutputFileSizeBytes, runRes.ElapsedMs)
	}
	return ExitOK
}

func runBuildOrExec(ctx context.Context, cmdName string, args []string, buildOnly bool, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmdName, flag.ContinueOnError)
	fs.SetOutput(stderr)

	inputPath := fs.String("i", "", "input media file path (required)")
	outputPath := fs.String("o", "", "optional explicit output file path")
	presetID := fs.String("preset", "", "preset ID to load as base config")
	configFile := fs.String("config", "", "path to TaskConfig JSON file")
	vcodec := fs.String("vcodec", "", "video codec override")
	acodec := fs.String("acodec", "", "audio codec override")
	crf := fs.Int("crf", 0, "CRF quality value")
	speedPreset := fs.String("speed-preset", "", "encoder speed preset")
	resolution := fs.String("resolution", "", "output resolution WxH")
	crop := fs.String("crop", "", "crop filter W:H:X:Y")
	rotate := fs.String("rotate", "", "rotate filter transpose=1|2|3")
	speed := fs.String("speed", "", "playback speed 0.25-4.0")
	volume := fs.String("volume", "", "volume multiplier")
	normalize := fs.Bool("normalize", false, "enable EBU R128 loudnorm")
	watermark := fs.String("watermark", "", "watermark image path")
	watermarkPos := fs.String("watermark-pos", "bottom-right", "watermark position")
	aspect := fs.String("aspect", "", "aspect ratio convert H2V-I|H2V-T|H2V-B|V2H-I|V2H-T|V2H-B")
	bgImage := fs.String("bg-image", "", "background image for H2V-I/V2H-I")
	startTime := fs.String("start", "", "clip start time")
	endTime := fs.String("end", "", "clip end time or duration")
	clipMode := fs.String("clip-mode", "cut", "clip mode: cut or extract")
	copyCodec := fs.Bool("copy", false, "use stream copy when clipping")
	customArgs := fs.String("custom-args", "", "raw FFmpeg arguments")
	dryRun := fs.Bool("dry-run", false, "build and validate without executing FFmpeg")
	asJSON := fs.Bool("json", false, "output JSON envelope")

	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}
	if strings.TrimSpace(*inputPath) == "" {
		return emitError(*asJSON, cmdName, "missing required flag -i <input>", []string{"Run `ff-intelligent guide --json` for full usage examples."}, stdout, stderr, ExitInvalidArg)
	}

	cfg := model.DefaultTaskConfig()
	if *presetID != "" {
		p, err := preset.Get(*presetID)
		if err != nil {
			return emitError(*asJSON, cmdName, err.Error(), []string{"Run `ff-intelligent preset list --json` to view valid preset IDs."}, stdout, stderr, ExitInvalidArg)
		}
		cfg = p.Config
	}
	if *configFile != "" {
		raw, err := os.ReadFile(*configFile)
		if err != nil {
			return emitError(*asJSON, cmdName, err.Error(), nil, stdout, stderr, ExitInvalidArg)
		}
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return emitError(*asJSON, cmdName, "invalid config JSON: "+err.Error(), []string{"Run `ff-intelligent schema` to inspect the TaskConfig schema."}, stdout, stderr, ExitInvalidArg)
		}
	}

	if *vcodec != "" {
		cfg.Transcode.VideoCodec = *vcodec
	}
	if *acodec != "" {
		cfg.Transcode.AudioCodec = *acodec
	}
	if *crf > 0 {
		cfg.Transcode.QualityMode = "crf"
		cfg.Transcode.QualityValue = *crf
	}
	if *speedPreset != "" {
		cfg.Transcode.Preset = *speedPreset
	}
	if *resolution != "" {
		if *aspect != "" {
			cfg.Filters.TargetResolution = *resolution
		} else {
			cfg.Transcode.Resolution = *resolution
		}
	}
	if *crop != "" {
		cfg.Filters.Crop = *crop
	}
	if *rotate != "" {
		cfg.Filters.Rotate = *rotate
	}
	if *speed != "" {
		cfg.Filters.Speed = *speed
	}
	if *volume != "" {
		cfg.Filters.Volume = *volume
	}
	if *normalize {
		cfg.Filters.AudioNormalize = true
	}
	if *watermark != "" {
		cfg.Filters.WatermarkPath = *watermark
		cfg.Filters.WatermarkPosition = *watermarkPos
	}
	if *aspect != "" {
		cfg.Filters.AspectConvert = *aspect
		cfg.Filters.BgImagePath = *bgImage
		if cfg.Filters.TargetResolution == "" {
			if strings.HasPrefix(*aspect, "H") {
				cfg.Filters.TargetResolution = "1080x1920"
			} else {
				cfg.Filters.TargetResolution = "1920x1080"
			}
		}
	}
	if *startTime != "" || *endTime != "" {
		cfg.Clip = &model.ClipConfig{
			ClipMode:          *clipMode,
			StartTime:         *startTime,
			EndTimeOrDuration: *endTime,
			UseCopyCodec:      *copyCodec,
		}
	}
	if *customArgs != "" {
		cfg.CustomCommand = &model.CustomCommandConfig{
			RawArgs:         *customArgs,
			OutputExtension: cfg.Transcode.OutputExtension,
		}
	}

	return executeOrPreviewFFmpeg(ctx, cmdName, *inputPath, *outputPath, cfg, buildOnly || *dryRun, *asJSON, stdout, stderr)
}

func runMerge(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	fs.SetOutput(stderr)

	filesCSV := fs.String("files", "", "comma-separated list of videos to merge")
	contentFile := fs.String("i", "", "single content video (used with --intro/--outro)")
	outputPath := fs.String("o", "", "output video path")
	mode := fs.String("mode", "ts_concat", "merge mode: ts_concat | concat_protocol | filter_complex")
	resolution := fs.String("resolution", "1920x1080", "target resolution for filter_complex")
	fps := fs.Int("fps", 30, "target FPS for filter_complex")
	intro := fs.String("intro", "", "optional intro video path")
	outro := fs.String("outro", "", "optional outro video path")
	dryRun := fs.Bool("dry-run", false, "preview command without executing")
	asJSON := fs.Bool("json", false, "output JSON envelope")

	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}

	var list []string
	if strings.TrimSpace(*filesCSV) != "" {
		for _, p := range strings.Split(*filesCSV, ",") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				list = append(list, trimmed)
			}
		}
	}
	if len(list) < 2 && *intro == "" && *outro == "" {
		return emitError(*asJSON, "merge", "merge requires --files with at least 2 files, or -i with --intro/--outro", nil, stdout, stderr, ExitInvalidArg)
	}

	cfg := model.DefaultTaskConfig()
	cfg.Merge = &model.MergeConfig{
		MergeMode:        *mode,
		TargetResolution: *resolution,
		TargetFPS:        *fps,
		FileList:         list,
		IntroPath:        *intro,
		OutroPath:        *outro,
	}
	in := *contentFile
	if in == "" && len(list) > 0 {
		in = list[0]
	}
	return executeOrPreviewFFmpeg(ctx, "merge", in, *outputPath, cfg, *dryRun, *asJSON, stdout, stderr)
}

func runAvsMix(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("avsmix", flag.ContinueOnError)
	fs.SetOutput(stderr)

	inputPath := fs.String("i", "", "input video path (required)")
	outputPath := fs.String("o", "", "output video path")
	audioPath := fs.String("audio", "", "external audio track path")
	replaceAudio := fs.Bool("replace-audio", true, "replace original audio track")
	subtitlePath := fs.String("subtitle", "", "subtitle file path (.srt/.ass)")
	subMode := fs.String("sub-mode", "embed", "subtitle mode: embed | burn")
	subLang := fs.String("sub-lang", "", "subtitle language code (e.g. chi, eng)")
	dryRun := fs.Bool("dry-run", false, "preview command without executing")
	asJSON := fs.Bool("json", false, "output JSON envelope")

	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}
	if strings.TrimSpace(*inputPath) == "" {
		return emitError(*asJSON, "avsmix", "missing required flag -i <video>", nil, stdout, stderr, ExitInvalidArg)
	}
	if *audioPath == "" && *subtitlePath == "" {
		return emitError(*asJSON, "avsmix", "provide at least one of --audio or --subtitle", nil, stdout, stderr, ExitInvalidArg)
	}

	cfg := model.DefaultTaskConfig()
	cfg.AvsMix = &model.AudioSubtitleConfig{
		ExternalAudioPath: *audioPath,
		SubtitlePath:      *subtitlePath,
		SubtitleMode:      *subMode,
		SubtitleLanguage:  *subLang,
		ReplaceAudio:      *replaceAudio,
	}
	return executeOrPreviewFFmpeg(ctx, "avsmix", *inputPath, *outputPath, cfg, *dryRun, *asJSON, stdout, stderr)
}

func runAutoCut(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("auto-cut", flag.ContinueOnError)
	fs.SetOutput(stderr)

	inputPath := fs.String("i", "", "input media file path (required)")
	outputPath := fs.String("o", "", "output file path")
	edit := fs.String("edit", "audio", "edit detection mode: audio | motion | subtitle")
	threshold := fs.String("threshold", "0.04", "edit threshold")
	margin := fs.String("margin", "", "margin around kept segments (e.g. 0.3s)")
	whenSilent := fs.String("when-silent", "cut", "action for silent sections")
	whenNormal := fs.String("when-normal", "nil", "action for normal sections")
	vcodec := fs.String("vcodec", "", "video codec override")
	dryRun := fs.Bool("dry-run", false, "preview auto-editor command without executing")
	asJSON := fs.Bool("json", false, "output JSON envelope")

	if err := fs.Parse(args); err != nil {
		return ExitInvalidArg
	}
	if strings.TrimSpace(*inputPath) == "" {
		return emitError(*asJSON, "auto-cut", "missing required flag -i <input>", nil, stdout, stderr, ExitInvalidArg)
	}

	settings, _ := config.Load()
	aeBin, _ := ffmpeg.ResolveBinary("auto-editor", settings.AutoEditorPath)
	if !*dryRun && aeBin == "" {
		return emitError(*asJSON, "auto-cut", "auto-editor binary not found", []string{"Install auto-editor v30.1+ or configure auto_editor_path in settings.json."}, stdout, stderr, ExitMissingDep)
	}

	p := autoeditor.Params{
		Edit:        *edit,
		Threshold:   *threshold,
		Margin:      *margin,
		WhenSilent:  *whenSilent,
		WhenNormal:  *whenNormal,
		VideoCodec:  *vcodec,
		PreviewMode: *dryRun && *outputPath == "",
	}
	cmdArgs := autoeditor.BuildCommand(*inputPath, p, aeBin, *outputPath)

	if *dryRun {
		data := map[string]any{
			"binary":  cmdArgs[0],
			"args":    cmdArgs[1:],
			"command": ffmpeg.FormatCommand(cmdArgs[0], cmdArgs[1:]),
		}
		if *asJSON {
			writeJSON(stdout, Envelope{OK: true, Command: "auto-cut", Data: data})
		} else {
			fmt.Fprintln(stdout, data["command"])
		}
		return ExitOK
	}

	if _, err := autoeditor.ValidateLocalInput(*inputPath); err != nil {
		return emitError(*asJSON, "auto-cut", err.Error(), nil, stdout, stderr, ExitInvalidArg)
	}

	res, err := autoeditor.RunSingle(ctx, cmdArgs, *outputPath, nil)
	if err != nil {
		if *asJSON {
			writeJSON(stdout, Envelope{OK: false, Command: "auto-cut", Data: res, Error: err.Error()})
		} else {
			fmt.Fprintf(stderr, "auto-editor failed: %v\n", err)
		}
		return ExitRuntime
	}

	if *asJSON {
		writeJSON(stdout, Envelope{OK: true, Command: "auto-cut", Data: res})
	} else {
		fmt.Fprintf(stdout, "Done: %s (%d bytes in %dms)\n", res.OutputPath, res.OutputFileSizeBytes, res.ElapsedMs)
	}
	return ExitOK
}

func runPreset(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: ff-intelligent preset <list|show> [id] [--json]")
		return ExitInvalidArg
	}
	sub := args[0]
	fs := flag.NewFlagSet("preset "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "output JSON envelope")
	if err := fs.Parse(args[1:]); err != nil {
		return ExitInvalidArg
	}

	switch sub {
	case "list":
		items, err := preset.List()
		if err != nil {
			return emitError(*asJSON, "preset list", err.Error(), nil, stdout, stderr, ExitRuntime)
		}
		if *asJSON {
			writeJSON(stdout, Envelope{OK: true, Command: "preset list", Data: items})
			return ExitOK
		}
		for _, p := range items {
			fmt.Fprintf(stdout, "%-24s %s — %s\n", p.ID, p.Name, p.Description)
		}
		return ExitOK
	case "show":
		if fs.NArg() < 1 {
			return emitError(*asJSON, "preset show", "preset show requires an id", nil, stdout, stderr, ExitInvalidArg)
		}
		p, err := preset.Get(fs.Arg(0))
		if err != nil {
			return emitError(*asJSON, "preset show", err.Error(), nil, stdout, stderr, ExitInvalidArg)
		}
		if *asJSON {
			writeJSON(stdout, Envelope{OK: true, Command: "preset show", Data: p})
			return ExitOK
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(p)
		return ExitOK
	default:
		fmt.Fprintf(stderr, "unknown preset subcommand: %s\n", sub)
		return ExitInvalidArg
	}
}
