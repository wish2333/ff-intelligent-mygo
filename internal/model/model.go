package model

import (
	"fmt"
	"sync"
	"time"
)

// TaskState represents the lifecycle state of a conversion task.
type TaskState string

const (
	StatePending   TaskState = "pending"
	StateRunning   TaskState = "running"
	StatePaused    TaskState = "paused"
	StateCompleted TaskState = "completed"
	StateFailed    TaskState = "failed"
	StateCancelled TaskState = "cancelled"
)

// ValidTransitions defines the allowed task state transitions matching docs/StateMachine.md.
var ValidTransitions = map[TaskState]map[TaskState]bool{
	StatePending:   {StateRunning: true, StateCancelled: true},
	StateRunning:   {StatePaused: true, StateCompleted: true, StateFailed: true, StateCancelled: true},
	StatePaused:    {StateRunning: true, StateCancelled: true},
	StateFailed:    {StatePending: true},
	StateCompleted: {StatePending: true},
	StateCancelled: {StatePending: true},
}

// TranscodeConfig holds FFmpeg encoding parameters.
type TranscodeConfig struct {
	VideoCodec      string `json:"video_codec"`
	AudioCodec      string `json:"audio_codec"`
	VideoBitrate    string `json:"video_bitrate,omitempty"`
	AudioBitrate    string `json:"audio_bitrate,omitempty"`
	Resolution      string `json:"resolution,omitempty"`
	Framerate       string `json:"framerate,omitempty"`
	OutputExtension string `json:"output_extension"`
	QualityMode     string `json:"quality_mode,omitempty"` // "crf", "cq", "qp"
	QualityValue    int    `json:"quality_value,omitempty"`
	Preset          string `json:"preset,omitempty"`
	PixelFormat     string `json:"pixel_format,omitempty"`
	MaxBitrate      string `json:"max_bitrate,omitempty"`
	Bufsize         string `json:"bufsize,omitempty"`
	StripMetadata   bool   `json:"strip_metadata,omitempty"`
	NoUpscale       bool   `json:"no_upscale,omitempty"`
}

// DefaultTranscodeConfig returns the standard defaults matching ff-intelligent-neo.
func DefaultTranscodeConfig() TranscodeConfig {
	return TranscodeConfig{
		VideoCodec:      "libx264",
		AudioCodec:      "aac",
		OutputExtension: ".mp4",
	}
}

// FilterConfig holds FFmpeg video/audio filter parameters.
type FilterConfig struct {
	Rotate            string `json:"rotate,omitempty"`
	Crop              string `json:"crop,omitempty"`
	WatermarkPath     string `json:"watermark_path,omitempty"`
	WatermarkPosition string `json:"watermark_position,omitempty"`
	WatermarkMargin   int    `json:"watermark_margin,omitempty"`
	Volume            string `json:"volume,omitempty"`
	Speed             string `json:"speed,omitempty"`
	AudioNormalize    bool   `json:"audio_normalize,omitempty"`
	TargetLoudness    int    `json:"target_loudness,omitempty"`
	TruePeak          int    `json:"true_peak,omitempty"`
	LRA               int    `json:"lra,omitempty"`
	AspectConvert     string `json:"aspect_convert,omitempty"` // H2V-I, H2V-T, H2V-B, V2H-I, V2H-T, V2H-B
	TargetResolution  string `json:"target_resolution,omitempty"`
	BgImagePath       string `json:"bg_image_path,omitempty"`
}

// DefaultFilterConfig returns default filter settings.
func DefaultFilterConfig() FilterConfig {
	return FilterConfig{
		WatermarkPosition: "bottom-right",
		WatermarkMargin:   10,
		TargetLoudness:    -16,
		TruePeak:          -1,
		LRA:               11,
	}
}

// ClipConfig holds video clipping parameters.
type ClipConfig struct {
	ClipMode          string `json:"clip_mode"` // "extract" | "cut"
	StartTime         string `json:"start_time,omitempty"`
	EndTimeOrDuration string `json:"end_time_or_duration,omitempty"`
	UseCopyCodec      bool   `json:"use_copy_codec"`
}

// MergeConfig holds multi-video concatenation parameters.
type MergeConfig struct {
	MergeMode        string   `json:"merge_mode"` // "ts_concat" | "concat_protocol" | "filter_complex"
	TargetResolution string   `json:"target_resolution,omitempty"`
	TargetFPS        int      `json:"target_fps,omitempty"`
	FileList         []string `json:"file_list,omitempty"`
	IntroPath        string   `json:"intro_path,omitempty"`
	OutroPath        string   `json:"outro_path,omitempty"`
}

// AudioSubtitleConfig holds external audio & subtitle mixing parameters.
type AudioSubtitleConfig struct {
	ExternalAudioPath string `json:"external_audio_path,omitempty"`
	SubtitlePath      string `json:"subtitle_path,omitempty"`
	SubtitleLanguage  string `json:"subtitle_language,omitempty"`
	SubtitleMode      string `json:"subtitle_mode,omitempty"` // "embed" | "burn"
	ReplaceAudio      bool   `json:"replace_audio"`
}

// CustomCommandConfig holds raw FFmpeg arguments.
type CustomCommandConfig struct {
	RawArgs         string `json:"raw_args"`
	OutputExtension string `json:"output_extension"`
}

// TaskConfig is the complete configuration for a single conversion task.
type TaskConfig struct {
	Transcode        TranscodeConfig      `json:"transcode"`
	Filters          FilterConfig         `json:"filters"`
	Clip             *ClipConfig          `json:"clip,omitempty"`
	Merge            *MergeConfig         `json:"merge,omitempty"`
	AvsMix           *AudioSubtitleConfig `json:"avsmix,omitempty"`
	CustomCommand    *CustomCommandConfig `json:"custom_command,omitempty"`
	AutoEditorParams map[string]any       `json:"auto_editor_params,omitempty"`
	OutputDir        string               `json:"output_dir,omitempty"`
}

// DefaultTaskConfig returns a TaskConfig with standard defaults.
func DefaultTaskConfig() TaskConfig {
	return TaskConfig{
		Transcode: DefaultTranscodeConfig(),
		Filters:   DefaultFilterConfig(),
	}
}

// TaskProgress is an immutable progress snapshot.
type TaskProgress struct {
	Percent            float64 `json:"percent"`
	CurrentSeconds     float64 `json:"current_seconds"`
	TotalSeconds       float64 `json:"total_seconds"`
	Speed              string  `json:"speed,omitempty"`
	FPS                string  `json:"fps,omitempty"`
	Frame              int     `json:"frame,omitempty"`
	EstimatedRemaining string  `json:"estimated_remaining,omitempty"`
}

// Task represents a single queued or running media processing task.
type Task struct {
	ID                  string       `json:"id"`
	FilePath            string       `json:"file_path"`
	FileName            string       `json:"file_name"`
	FileSizeBytes       int64        `json:"file_size_bytes"`
	DurationSeconds     float64      `json:"duration_seconds"`
	Config              TaskConfig   `json:"config"`
	HasCustomClip       bool         `json:"has_custom_clip,omitempty"`
	HasCustomConfig     bool         `json:"has_custom_config,omitempty"`
	TaskType            string       `json:"task_type"` // "ffmpeg" | "auto_editor"
	State               TaskState    `json:"state"`
	Progress            TaskProgress `json:"progress"`
	OutputPath          string       `json:"output_path,omitempty"`
	OutputFileSizeBytes int64        `json:"output_file_size_bytes,omitempty"`
	Error               string       `json:"error,omitempty"`
	LogLines            []string     `json:"log_lines,omitempty"`
	CreatedAt           string       `json:"created_at"`
	StartedAt           string       `json:"started_at,omitempty"`
	CompletedAt         string       `json:"completed_at,omitempty"`

	mu sync.Mutex
}

// CanTransition returns whether transitioning to next is valid.
func (t *Task) CanTransition(next TaskState) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return ValidTransitions[t.State][next]
}

// Transition moves the task to next state, returning the previous state.
func (t *Task) Transition(next TaskState) (TaskState, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !ValidTransitions[t.State][next] {
		return t.State, fmt.Errorf("invalid task state transition: %s -> %s", t.State, next)
	}
	prev := t.State
	t.State = next
	now := time.Now().Format(time.RFC3339)
	if next == StateRunning && t.StartedAt == "" {
		t.StartedAt = now
	}
	if next == StateCompleted || next == StateFailed || next == StateCancelled {
		t.CompletedAt = now
	}
	return prev, nil
}

// Reset clears terminal state fields and transitions completed/cancelled -> pending.
func (t *Task) Reset() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.State != StateCompleted && t.State != StateCancelled {
		return fmt.Errorf("reset only allowed from completed or cancelled, got %s", t.State)
	}
	t.Error = ""
	t.Progress = TaskProgress{}
	t.OutputPath = ""
	t.OutputFileSizeBytes = 0
	t.LogLines = nil
	t.StartedAt = ""
	t.CompletedAt = ""
	t.State = StatePending
	return nil
}

// AppendLog appends a log line thread-safely, retaining the last 500 lines.
func (t *Task) AppendLog(line string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.LogLines = append(t.LogLines, line)
	if len(t.LogLines) > 500 {
		t.LogLines = t.LogLines[len(t.LogLines)-500:]
	}
}

// SetProgress updates the progress snapshot thread-safely.
func (t *Task) SetProgress(p TaskProgress) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Progress = p
}

// Preset is a reusable named TaskConfig.
type Preset struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Config      TaskConfig `json:"config"`
	IsDefault   bool       `json:"is_default,omitempty"`
}

// AppSettings holds application-level preferences persisted to settings.json.
type AppSettings struct {
	MaxWorkers       int    `json:"max_workers"`
	DefaultOutputDir string `json:"default_output_dir"`
	FFmpegPath       string `json:"ffmpeg_path"`
	FFprobePath      string `json:"ffprobe_path"`
	AutoEditorPath   string `json:"auto_editor_path"`
	Theme            string `json:"theme"`    // "auto" | "light" | "dark"
	Language         string `json:"language"` // "auto" | "zh-CN" | "en-US"
}

// DefaultAppSettings returns standard app settings.
func DefaultAppSettings() AppSettings {
	return AppSettings{
		MaxWorkers: 2,
		Theme:      "auto",
		Language:   "auto",
	}
}
