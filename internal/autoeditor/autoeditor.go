package autoeditor

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"ff-intelligent-mygo/internal/proc"
)

// SupportedExtensions matches core/auto_editor_runner.py SUPPORTED_EXTENSIONS.
var SupportedExtensions = map[string]bool{
	".mp4": true, ".mov": true, ".mkv": true, ".m4v": true,
	".mp3": true, ".wav": true, ".m4a": true, ".aac": true,
}

var urlSchemes = map[string]bool{
	"http": true, "https": true, "ftp": true, "ftps": true, "rtsp": true, "rtmp": true,
}

var editActions = map[string]bool{
	"audio": true, "motion": true, "subtitle": true,
}

// Params holds all supported auto-editor CLI options.
type Params struct {
	Edit            string   `json:"edit,omitempty"` // audio | motion | subtitle
	AudioThreshold  string   `json:"audio_threshold,omitempty"`
	MotionThreshold string   `json:"motion_threshold,omitempty"`
	Threshold       string   `json:"threshold,omitempty"`
	Margin          string   `json:"margin,omitempty"`
	Smooth          string   `json:"smooth,omitempty"`
	WhenSilent      string   `json:"when_silent,omitempty"` // default: cut
	WhenNormal      string   `json:"when_normal,omitempty"` // default: nil
	CutOutRanges    []string `json:"cut_out_ranges,omitempty"`
	AddInRanges     []string `json:"add_in_ranges,omitempty"`
	SetActionRanges []string `json:"set_action_ranges,omitempty"`
	FrameRate       string   `json:"frame_rate,omitempty"`
	SampleRate      string   `json:"sample_rate,omitempty"`
	Resolution      string   `json:"resolution,omitempty"`
	VN              bool     `json:"vn,omitempty"`
	AN              bool     `json:"an,omitempty"`
	SN              bool     `json:"sn,omitempty"`
	DN              bool     `json:"dn,omitempty"`
	VideoCodec      string   `json:"video_codec,omitempty"`
	AudioCodec      string   `json:"audio_codec,omitempty"`
	VideoBitrate    string   `json:"video_bitrate,omitempty"`
	AudioBitrate    string   `json:"audio_bitrate,omitempty"`
	CRF             string   `json:"crf,omitempty"`
	AudioLayout     string   `json:"audio_layout,omitempty"`
	AudioNormalize  string   `json:"audio_normalize,omitempty"`
	NoCache         bool     `json:"no_cache,omitempty"`
	Open            bool     `json:"open,omitempty"`
	Faststart       *bool    `json:"faststart,omitempty"` // default true; false -> --no-faststart
	Fragmented      bool     `json:"fragmented,omitempty"`
	PreviewMode     bool     `json:"_preview_mode,omitempty"`
}

// Segment represents a parsed line from auto-editor `--progress machine` stdout.
type Segment struct {
	Type       string  `json:"type"` // "progress" | "log"
	Title      string  `json:"title,omitempty"`
	Current    float64 `json:"current,omitempty"`
	Total      float64 `json:"total,omitempty"`
	Progress   float64 `json:"progress,omitempty"`
	ETASeconds float64 `json:"eta_seconds,omitempty"`
	Message    string  `json:"message,omitempty"`
}

// RunResult summarizes an auto-editor execution.
type RunResult struct {
	Args                []string `json:"args"`
	OutputPath          string   `json:"output_path"`
	OutputFileSizeBytes int64    `json:"output_file_size_bytes"`
	ElapsedMs           int64    `json:"elapsed_ms"`
	ExitCode            int      `json:"exit_code"`
	Logs                []string `json:"logs,omitempty"`
}

var segmentRe = regexp.MustCompile(`^(.+?)~(\d+(?:\.\d+)?)~(\d+(?:\.\d+)?)~(\d+(?:\.\d+)?)\s*$`)

// ValidateLocalInput validates a local input file for auto-editor processing.
func ValidateLocalInput(inputFile string) (string, error) {
	if idx := strings.Index(inputFile, "://"); idx > 0 {
		scheme := strings.ToLower(inputFile[:idx])
		if urlSchemes[scheme] {
			return "", fmt.Errorf("URL input is not supported for auto-editor")
		}
	}

	abs, err := filepath.Abs(inputFile)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err != nil {
		return "", fmt.Errorf("File not found: %s", inputFile)
	}
	ext := strings.ToLower(filepath.Ext(abs))
	if !SupportedExtensions[ext] {
		keys := make([]string, 0, len(SupportedExtensions))
		for k := range SupportedExtensions {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return "", fmt.Errorf("Unsupported file format '%s'. Supported: %s", ext, strings.Join(keys, ", "))
	}
	return abs, nil
}

// BuildCommand builds the auto-editor argv slice (including binary at index 0).
func BuildCommand(inputFile string, p Params, autoEditorPath, outputPath string) []string {
	if autoEditorPath == "" {
		autoEditorPath = "auto-editor"
	}
	cmd := []string{autoEditorPath, inputFile, "--progress", "machine"}

	editMethod := p.Edit
	if editMethod == "" {
		editMethod = "audio"
	}
	if editActions[editMethod] {
		thresh := p.Threshold
		if editMethod == "audio" && p.AudioThreshold != "" {
			thresh = p.AudioThreshold
		} else if editMethod == "motion" && p.MotionThreshold != "" {
			thresh = p.MotionThreshold
		}
		if thresh != "" {
			cmd = append(cmd, "--edit", editMethod+":"+thresh)
		} else {
			cmd = append(cmd, "--edit", editMethod)
		}
	}

	if p.Margin != "" {
		cmd = append(cmd, "--margin", p.Margin)
	}
	if p.Smooth != "" {
		cmd = append(cmd, "--smooth", p.Smooth)
	}
	whenSilent := p.WhenSilent
	if whenSilent == "" {
		whenSilent = "cut"
	}
	if whenSilent != "nil" {
		cmd = append(cmd, "--when-silent", whenSilent)
	}
	if p.WhenNormal != "" && p.WhenNormal != "nil" {
		cmd = append(cmd, "--when-normal", p.WhenNormal)
	}

	for _, r := range p.CutOutRanges {
		cmd = append(cmd, "--cut-out", r)
	}
	for _, r := range p.AddInRanges {
		cmd = append(cmd, "--add-in", r)
	}
	for _, r := range p.SetActionRanges {
		cmd = append(cmd, "--set-action", r)
	}

	if p.FrameRate != "" {
		cmd = append(cmd, "--frame-rate", p.FrameRate)
	}
	if p.SampleRate != "" {
		cmd = append(cmd, "--sample-rate", p.SampleRate)
	}
	if p.Resolution != "" {
		cmd = append(cmd, "--resolution", p.Resolution)
	}
	if p.VN {
		cmd = append(cmd, "-vn")
	}
	if p.AN {
		cmd = append(cmd, "-an")
	}
	if p.SN {
		cmd = append(cmd, "-sn")
	}
	if p.DN {
		cmd = append(cmd, "-dn")
	}
	if p.VideoCodec != "" {
		cmd = append(cmd, "--video-codec", p.VideoCodec)
	}
	if p.AudioCodec != "" {
		cmd = append(cmd, "--audio-codec", p.AudioCodec)
	}
	if p.VideoBitrate != "" {
		cmd = append(cmd, "-b:v", p.VideoBitrate)
	}
	if p.AudioBitrate != "" {
		cmd = append(cmd, "-b:a", p.AudioBitrate)
	}
	if p.CRF != "" {
		cmd = append(cmd, "-crf", p.CRF)
	}
	if p.AudioLayout != "" {
		cmd = append(cmd, "--audio-layout", p.AudioLayout)
	}
	if p.AudioNormalize != "" {
		cmd = append(cmd, "--audio-normalize", p.AudioNormalize)
	}
	if p.NoCache {
		cmd = append(cmd, "--no-cache")
	}
	if p.Open {
		cmd = append(cmd, "--open")
	}
	if p.Faststart != nil && !*p.Faststart {
		cmd = append(cmd, "--no-faststart")
	}
	if p.Fragmented {
		cmd = append(cmd, "--fragmented")
	}

	if p.PreviewMode {
		cmd = append(cmd, "--output", filepath.Join(filepath.Dir(inputFile), "_preview_output.mp4"))
	} else if outputPath != "" {
		cmd = append(cmd, "--output", outputPath)
	}

	return cmd
}

// GenerateOutputPath creates a unique, traversal-safe output path inside outputDir.
func GenerateOutputPath(inputFile, outputDir, taskID, ext string) (string, error) {
	absDir, err := filepath.Abs(outputDir)
	if err != nil {
		return "", err
	}
	st, err := os.Stat(absDir)
	if err != nil {
		return "", fmt.Errorf("Output directory does not exist: %s", outputDir)
	}
	if !st.IsDir() {
		return "", fmt.Errorf("Output path is not a directory: %s", outputDir)
	}

	normalized := strings.ReplaceAll(inputFile, "\\", "/")
	if strings.Contains(normalized, "..") {
		return "", fmt.Errorf("Invalid input file name for path generation: %s", inputFile)
	}

	base := filepath.Base(inputFile)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if ext == "" {
		ext = ".mp4"
	} else if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	shortID := taskID
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	filename := fmt.Sprintf("%s_%s%s", stem, shortID, ext)
	outPath := filepath.Join(absDir, filename)

	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return "", err
	}
	prefix := absDir
	if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		prefix += string(os.PathSeparator)
	}
	if !strings.HasPrefix(absOut, prefix) {
		return "", fmt.Errorf("Output path traversal detected")
	}
	return absOut, nil
}

// ParseSegment parses one `--progress machine` segment from auto-editor stdout.
func ParseSegment(segment string) *Segment {
	s := strings.TrimSpace(segment)
	if s == "" {
		return nil
	}
	if m := segmentRe.FindStringSubmatch(s); len(m) == 5 {
		cur, _ := strconv.ParseFloat(m[2], 64)
		tot, _ := strconv.ParseFloat(m[3], 64)
		eta, _ := strconv.ParseFloat(m[4], 64)
		pct := 0.0
		if tot > 0 {
			pct = math.Round((cur/tot*100)*10) / 10
		}
		return &Segment{
			Type:       "progress",
			Title:      m[1],
			Current:    cur,
			Total:      tot,
			Progress:   pct,
			ETASeconds: eta,
		}
	}
	return &Segment{Type: "log", Message: s}
}

// RunSingle executes auto-editor with NO_COLOR=1 and parses `--progress machine` stdout.
func RunSingle(ctx context.Context, args []string, outputPath string, onSegment func(Segment)) (RunResult, error) {
	if len(args) == 0 {
		return RunResult{}, fmt.Errorf("empty auto-editor command")
	}
	start := time.Now()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	proc.ConfigureCmd(cmd)
	cmd.Env = append(os.Environ(), "NO_COLOR=1")

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return RunResult{}, err
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return RunResult{}, fmt.Errorf("failed to start auto-editor: %w", err)
	}

	var logs []string
	scanner := bufio.NewScanner(stdoutPipe)
	scanner.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		if atEOF && len(data) == 0 {
			return 0, nil, nil
		}
		if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF {
			return len(data), data, nil
		}
		return 0, nil, nil
	})
	for scanner.Scan() {
		seg := ParseSegment(scanner.Text())
		if seg == nil {
			continue
		}
		if seg.Type == "log" {
			logs = append(logs, seg.Message)
			if len(logs) > 25 {
				logs = logs[len(logs)-25:]
			}
		}
		if onSegment != nil {
			onSegment(*seg)
		}
	}

	waitErr := cmd.Wait()
	if s := strings.TrimSpace(stderrBuf.String()); s != "" {
		logs = append(logs, s)
	}
	res := RunResult{
		Args:       args,
		OutputPath: outputPath,
		ElapsedMs:  time.Since(start).Milliseconds(),
		Logs:       logs,
	}
	if waitErr != nil {
		if ee, ok := waitErr.(*exec.ExitError); ok {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = 1
		}
		return res, fmt.Errorf("auto-editor exited with code %d: %w", res.ExitCode, waitErr)
	}
	if st, err := os.Stat(outputPath); err == nil {
		res.OutputFileSizeBytes = st.Size()
	}
	return res, nil
}
