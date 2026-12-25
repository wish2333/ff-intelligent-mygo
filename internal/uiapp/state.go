package uiapp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"ff-intelligent-mygo/internal/autoeditor"
	"ff-intelligent-mygo/internal/config"
	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/preset"
	"ff-intelligent-mygo/internal/queue"
	"ff-intelligent-mygo/internal/runner"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// AppState holds reactive signals shared across all 7 native UI pages.
type AppState struct {
	// Navigation & Global
	Page                *ui.Signal[string] // "queue" | "config" | "avsmix" | "merge" | "custom" | "autocut" | "settings"
	ConfigTab           *ui.Signal[string] // "transcode" | "filters" | "clip" | "tools"
	ConfigSplitWidth    *ui.Signal[float32]
	ConfigPreviewHidden *ui.Signal[bool]
	EditingConfigTaskID *ui.Signal[string]
	savedGlobalConfig   *model.TaskConfig
	CmdPalette          *command.State
	Language            *ui.Signal[string] // "zh-CN" | "en-US"
	Theme               *ui.Signal[string] // "system" | "light" | "dark"
	Revision            *ui.Signal[int]
	LogRevision         *ui.Signal[int]
	LogTaskID           *ui.Signal[string]
	LogFindOpen         *ui.Signal[bool]
	LogFindQuery        *ui.Signal[string]
	LogFindMatch        *ui.Signal[int]
	DragHover           *ui.Signal[bool]
	KeepAwakeActive     *ui.Signal[bool]
	QueueFilter         *ui.Signal[string] // "all" | "pending" | "running" | "completed" | "failed"
	QueueSearch         *ui.Signal[string]
	SelectedTaskIDs     *ui.Signal[[]string]

	// Fine-grained per-task progress signals (isolated from global Revision)
	progressMu      sync.Mutex
	progressSignals map[string]*ui.Signal[model.TaskProgress]

	// Runtime handles (main-thread marshaling & native desktop integration)
	nativeRuntime    bool
	uiCtx            *ui.Context
	window           *mygo.Window
	powerMu          sync.Mutex
	releaseKeepAwake func()
	lastRunning      int

	// Backend Core
	Queue   *queue.Queue
	Manager *runner.Manager

	// Settings Signals
	FFmpegPath       *ui.Signal[string]
	FFprobePath      *ui.Signal[string]
	AutoEditorPath   *ui.Signal[string]
	DefaultOutputDir *ui.Signal[string]
	MaxWorkersText     *ui.Signal[string]
	DoctorShortSummary *ui.Signal[string]
	DoctorSummary      *ui.Signal[string]
	DiagSummary        *ui.Signal[string]
	LastProfilePath  *ui.Signal[string]
	KeepAwakeEnabled *ui.Signal[bool]
	NotifyOnDone     *ui.Signal[bool]

	// Preset Manager & Transcode Signals
	PresetRevision      *ui.Signal[int]
	SelectedPreset      *ui.Signal[string]
	ShowSavePreset      *ui.Signal[bool]
	NewPresetName       *ui.Signal[string]
	NewPresetDesc       *ui.Signal[string]
	ConfirmDeletePreset *ui.Signal[bool]
	VideoCodec          *ui.Signal[string]
	AudioCodec          *ui.Signal[string]
	QualityMode         *ui.Signal[string]
	QualityValue        *ui.Signal[string]
	SpeedPreset         *ui.Signal[string]
	Resolution          *ui.Signal[string]
	Framerate           *ui.Signal[string]
	VideoBitrate        *ui.Signal[string]
	AudioBitrate        *ui.Signal[string]
	PixelFormat         *ui.Signal[string]
	OutputExtension     *ui.Signal[string]
	MaxBitrate          *ui.Signal[string]
	Bufsize             *ui.Signal[string]
	StripMetadata       *ui.Signal[bool]
	NoUpscale           *ui.Signal[bool]

	// P1 Tools: Target File Size Calculator & 15s Preview Clip
	TargetSizeMB     *ui.Signal[string]
	CalcDurationSec  *ui.Signal[string]
	CalcBitrateValue *ui.Signal[string]
	CalcResultText   *ui.Signal[string]
	PreviewRunning   *ui.Signal[bool]
	PreviewLastPath  *ui.Signal[string]

	// P1 Tool: Media Inspector (ffprobe)
	ProbePath      *ui.Signal[string]
	ProbeLoading   *ui.Signal[bool]
	ProbeError     *ui.Signal[string]
	ProbeViewMode  *ui.Signal[string] // "parsed" | "raw"
	ProbeRevision  *ui.Signal[int]
	ProbeFindOpen  *ui.Signal[bool]
	ProbeFindQuery *ui.Signal[string]
	ProbeFindMatch *ui.Signal[int]
	probeMu       sync.RWMutex
	probeResult   *ffmpeg.DetailedMediaInfo

	// Filter Signals
	Rotate            *ui.Signal[string]
	AspectConvert     *ui.Signal[string]
	TargetResolution  *ui.Signal[string]
	BgImagePath       *ui.Signal[string]
	Crop              *ui.Signal[string]
	Volume            *ui.Signal[string]
	AudioNormalize    *ui.Signal[bool]
	TargetLoudness    *ui.Signal[string]
	TruePeak          *ui.Signal[string]
	LRA               *ui.Signal[string]
	Speed             *ui.Signal[string]
	WatermarkPath     *ui.Signal[string]
	WatermarkPosition *ui.Signal[string]
	WatermarkMargin   *ui.Signal[string]

	// Clip & Native Video Preview Signals
	ClipEnabled          *ui.Signal[bool]
	ClipMode             *ui.Signal[string]
	ClipStart            *ui.Signal[string]
	ClipEnd              *ui.Signal[string]
	ClipUseCopy          *ui.Signal[bool]
	ClipPreviewExpanded  *ui.Signal[bool]
	ClipTargetTaskID     *ui.Signal[string]
	PreviewVideoPath     *ui.Signal[string]
	PreviewVideoError    *ui.Signal[string]
	PreviewVideoDuration *ui.Signal[float64]
	PreviewScrubSec      *ui.Signal[float64]
	PreviewMuted         *ui.Signal[bool]
	PreviewRate          *ui.Signal[float64]
	ClipRangeStartSec    *ui.Signal[float64]
	ClipRangeEndSec      *ui.Signal[float64]
	PreviewPlayerRev     *ui.Signal[int]
	previewPlayer        *ui.VideoPlayer

	// Standalone Floating Video Preview Dialog Signals
	PreviewModalOpen     *ui.Signal[bool]
	PreviewModalPath     *ui.Signal[string]
	PreviewModalTaskID   *ui.Signal[string]
	PreviewModalError    *ui.Signal[string]
	PreviewModalDuration *ui.Signal[float64]
	PreviewModalScrubSec *ui.Signal[float64]
	PreviewModalMuted    *ui.Signal[bool]
	PreviewModalRate     *ui.Signal[float64]
	PreviewModalRev      *ui.Signal[int]
	modalPlayer          *ui.VideoPlayer

	// AudioSubtitle (AvsMix) Signals
	AvsVideoPath    *ui.Signal[string]
	AvsAudioPath    *ui.Signal[string]
	AvsSubtitlePath *ui.Signal[string]
	AvsSubtitleMode *ui.Signal[string] // "embed" | "burn"
	AvsSubtitleLang *ui.Signal[string]
	AvsReplaceAudio *ui.Signal[bool]

	// Merge Signals
	MergeFiles     *ui.Signal[[]string]
	MergeMode      *ui.Signal[string] // "ts_concat" | "concat_protocol" | "filter_complex"
	MergeTargetRes *ui.Signal[string]
	MergeTargetFPS *ui.Signal[string]
	MergeIntroPath *ui.Signal[string]
	MergeOutroPath *ui.Signal[string]

	// CustomCommand Signals
	CustomInputPath *ui.Signal[string]
	CustomRawArgs   *ui.Signal[string]
	CustomOutputExt *ui.Signal[string]

	// AutoCut (auto-editor) Signals
	ACInputPath  *ui.Signal[string]
	ACEditMethod *ui.Signal[string] // "audio" | "motion" | "subtitle"
	ACThreshold  *ui.Signal[string]
	ACMargin     *ui.Signal[string]
	ACWhenSilent *ui.Signal[string]
	ACWhenNormal *ui.Signal[string]
	ACVideoCodec *ui.Signal[string]
	ACAudioCodec *ui.Signal[string]
	ACCRF        *ui.Signal[string]
	ACFrameRate  *ui.Signal[string]
	ACResolution *ui.Signal[string]
	ACFaststart  *ui.Signal[bool]
	ACNoCache    *ui.Signal[bool]
}

// NewAppState initializes reactive signals from persisted settings and queue.
// Must be called on the UI main thread inside a view function so ui.Current() is captured.
func NewAppState() *AppState {
	settings, _ := config.Load()
	lang := settings.Language
	if lang != "en-US" {
		lang = "zh-CN"
	}
	theme := settings.Theme
	if theme == "" || theme == "auto" {
		theme = "system"
	}

	q := queue.New()
	_ = q.Load()

	st := &AppState{
		Page:                ui.NewSignal("queue"),
		ConfigTab:           ui.NewSignal("transcode"),
		ConfigSplitWidth:    ui.NewSignal[float32](320),
		ConfigPreviewHidden: ui.NewSignal(false),
		EditingConfigTaskID: ui.NewSignal(""),
		CmdPalette:          command.NewState(),
		Language:            ui.NewSignal(lang),
		Theme:               ui.NewSignal(theme),
		Revision:            ui.NewSignal(0),
		LogRevision:         ui.NewSignal(0),
		LogTaskID:           ui.NewSignal(""),
		LogFindOpen:         ui.NewSignal(false),
		LogFindQuery:        ui.NewSignal(""),
		LogFindMatch:        ui.NewSignal(0),
		DragHover:           ui.NewSignal(false),
		KeepAwakeActive:     ui.NewSignal(false),
		QueueFilter:         ui.NewSignal("all"),
		QueueSearch:         ui.NewSignal(""),
		SelectedTaskIDs:     ui.NewSignalFunc([]string{}, slices.Equal[[]string]),
		progressSignals:     make(map[string]*ui.Signal[model.TaskProgress]),
		uiCtx:               ui.Current(),
		Queue:               q,
		FFmpegPath:          ui.NewSignal(settings.FFmpegPath),
		FFprobePath:         ui.NewSignal(settings.FFprobePath),
		AutoEditorPath:      ui.NewSignal(settings.AutoEditorPath),
		DefaultOutputDir:    ui.NewSignal(settings.DefaultOutputDir),
		MaxWorkersText:      ui.NewSignal(strconv.Itoa(settings.MaxWorkers)),
		DoctorShortSummary:  ui.NewSignal(""),
		DoctorSummary:       ui.NewSignal(""),
		DiagSummary:         ui.NewSignal(""),
		LastProfilePath:     ui.NewSignal(""),
		KeepAwakeEnabled:    ui.NewSignal(true),
		NotifyOnDone:        ui.NewSignal(true),
		PresetRevision:      ui.NewSignal(0),
		SelectedPreset:      ui.NewSignal("builtin-h264-balanced"),
		ShowSavePreset:      ui.NewSignal(false),
		NewPresetName:       ui.NewSignal(""),
		NewPresetDesc:       ui.NewSignal(""),
		ConfirmDeletePreset: ui.NewSignal(false),
		VideoCodec:          ui.NewSignal("libx264"),
		AudioCodec:          ui.NewSignal("aac"),
		QualityMode:         ui.NewSignal("crf"),
		QualityValue:        ui.NewSignal("23"),
		SpeedPreset:         ui.NewSignal("medium"),
		Resolution:          ui.NewSignal(""),
		Framerate:           ui.NewSignal(""),
		VideoBitrate:        ui.NewSignal(""),
		AudioBitrate:        ui.NewSignal("192k"),
		PixelFormat:         ui.NewSignal("yuv420p"),
		OutputExtension:     ui.NewSignal(".mp4"),
		MaxBitrate:          ui.NewSignal(""),
		Bufsize:             ui.NewSignal(""),
		StripMetadata:       ui.NewSignal(false),
		NoUpscale:           ui.NewSignal(false),
		TargetSizeMB:        ui.NewSignal("25"),
		CalcDurationSec:     ui.NewSignal(""),
		CalcBitrateValue:    ui.NewSignal(""),
		CalcResultText:      ui.NewSignal(""),
		PreviewRunning:      ui.NewSignal(false),
		PreviewLastPath:     ui.NewSignal(""),
		ProbePath:           ui.NewSignal(""),
		ProbeLoading:        ui.NewSignal(false),
		ProbeError:          ui.NewSignal(""),
		ProbeViewMode:       ui.NewSignal("parsed"),
		ProbeRevision:       ui.NewSignal(0),
		ProbeFindOpen:       ui.NewSignal(false),
		ProbeFindQuery:      ui.NewSignal(""),
		ProbeFindMatch:      ui.NewSignal(0),
		Rotate:              ui.NewSignal(""),
		AspectConvert:       ui.NewSignal(""),
		TargetResolution:    ui.NewSignal(""),
		BgImagePath:         ui.NewSignal(""),
		Crop:                ui.NewSignal(""),
		Volume:              ui.NewSignal(""),
		AudioNormalize:      ui.NewSignal(false),
		TargetLoudness:      ui.NewSignal("-16"),
		TruePeak:            ui.NewSignal("-1"),
		LRA:                 ui.NewSignal("11"),
		Speed:               ui.NewSignal(""),
		WatermarkPath:       ui.NewSignal(""),
		WatermarkPosition:   ui.NewSignal("bottom-right"),
		WatermarkMargin:     ui.NewSignal("10"),
		ClipEnabled:          ui.NewSignal(false),
		ClipMode:             ui.NewSignal("cut"),
		ClipStart:            ui.NewSignal(""),
		ClipEnd:              ui.NewSignal(""),
		ClipUseCopy:          ui.NewSignal(true),
		ClipPreviewExpanded:  ui.NewSignal(false),
		ClipTargetTaskID:     ui.NewSignal(""),
		PreviewVideoPath:     ui.NewSignal(""),
		PreviewVideoError:    ui.NewSignal(""),
		PreviewVideoDuration: ui.NewSignal(0.0),
		PreviewScrubSec:      ui.NewSignal(0.0),
		PreviewMuted:         ui.NewSignal(false),
		PreviewRate:          ui.NewSignal(1.0),
		ClipRangeStartSec:    ui.NewSignal(0.0),
		ClipRangeEndSec:      ui.NewSignal(0.0),
		PreviewPlayerRev:     ui.NewSignal(0),
		PreviewModalOpen:     ui.NewSignal(false),
		PreviewModalPath:     ui.NewSignal(""),
		PreviewModalTaskID:   ui.NewSignal(""),
		PreviewModalError:    ui.NewSignal(""),
		PreviewModalDuration: ui.NewSignal(0.0),
		PreviewModalScrubSec: ui.NewSignal(0.0),
		PreviewModalMuted:    ui.NewSignal(false),
		PreviewModalRate:     ui.NewSignal(1.0),
		PreviewModalRev:      ui.NewSignal(0),
		AvsVideoPath:        ui.NewSignal(""),
		AvsAudioPath:        ui.NewSignal(""),
		AvsSubtitlePath:     ui.NewSignal(""),
		AvsSubtitleMode:     ui.NewSignal("embed"),
		AvsSubtitleLang:     ui.NewSignal("chi"),
		AvsReplaceAudio:     ui.NewSignal(true),
		MergeFiles:          ui.NewSignalFunc([]string{}, slices.Equal[[]string]),
		MergeMode:           ui.NewSignal("ts_concat"),
		MergeTargetRes:      ui.NewSignal(""),
		MergeTargetFPS:      ui.NewSignal(""),
		MergeIntroPath:      ui.NewSignal(""),
		MergeOutroPath:      ui.NewSignal(""),
		CustomInputPath:     ui.NewSignal(""),
		CustomRawArgs:       ui.NewSignal("-c:v libx264 -crf 23 -c:a aac"),
		CustomOutputExt:     ui.NewSignal(".mp4"),
		ACInputPath:         ui.NewSignal(""),
		ACEditMethod:        ui.NewSignal("audio"),
		ACThreshold:         ui.NewSignal("0.04"),
		ACMargin:            ui.NewSignal("0.2s"),
		ACWhenSilent:        ui.NewSignal("cut"),
		ACWhenNormal:        ui.NewSignal("nil"),
		ACVideoCodec:        ui.NewSignal(""),
		ACAudioCodec:        ui.NewSignal(""),
		ACCRF:               ui.NewSignal(""),
		ACFrameRate:         ui.NewSignal(""),
		ACResolution:        ui.NewSignal(""),
		ACFaststart:         ui.NewSignal(true),
		ACNoCache:           ui.NewSignal(false),
	}

	st.Manager = runner.NewManager(q, settings.MaxWorkers, func() {
		st.PostUI(func() {
			st.Bump()
		})
	})
	st.Manager.SetProgressHook(func(taskID string, p model.TaskProgress) {
		st.PostUI(func() {
			st.UpdateTaskProgress(taskID, p)
		})
	})
	st.Manager.SetLogHook(func(taskID string) {
		st.PostUI(func() {
			if st.LogTaskID.Peek() == taskID {
				st.LogRevision.Update(func(v int) int { return v + 1 })
			}
		})
	})
	st.Manager.SetActiveChangeHook(func(running, completed, failed int) {
		st.PostUI(func() {
			st.handleActiveChange(running, completed, failed)
		})
	})
	st.RefreshDoctor()
	st.RefreshDiagnostics()
	return st
}

// PostUI marshals fn onto the MyGo UI main thread so signals are never touched off-main.
func (s *AppState) PostUI(fn func()) {
	if s.uiCtx != nil {
		s.uiCtx.Post(fn)
		return
	}
	fn()
}

// PickFiles opens a native file dialog off the UI thread and delivers selected paths back on the UI thread.
func (s *AppState) PickFiles(title string, multiple bool, onPicked func([]string)) {
	if !s.nativeRuntime {
		return
	}
	parent := s.window
	go func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   parent,
			Title:    title,
			Multiple: multiple,
		})
		if err != nil || len(files) == 0 {
			return
		}
		s.PostUI(func() {
			onPicked(files)
		})
	}()
}

// PickFile opens a single-file native dialog and delivers the chosen path on the UI thread.
func (s *AppState) PickFile(title string, onPicked func(string)) {
	s.PickFiles(title, false, func(files []string) {
		if len(files) > 0 {
			onPicked(files[0])
		}
	})
}

// PickDirectory opens a native directory picker and delivers the chosen directory on the UI thread.
func (s *AppState) PickDirectory(title string, onPicked func(string)) {
	if !s.nativeRuntime {
		return
	}
	parent := s.window
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    parent,
			Title:     title,
			Directory: true,
		})
		if err != nil || len(dirs) == 0 {
			return
		}
		s.PostUI(func() {
			onPicked(dirs[0])
		})
	}()
}

// CopyText copies text to the native system clipboard and shows a toast confirmation.
func (s *AppState) CopyText(text, toast string) {
	if s.nativeRuntime && text != "" {
		mygo.Clipboard.WriteText(text)
	}
	if toast != "" {
		s.Notify(toast)
	}
}

// OpenOutputFile opens a finished media file with the system default player.
func (s *AppState) OpenOutputFile(path string) {
	if path == "" {
		return
	}
	if s.nativeRuntime {
		go func() {
			_ = mygo.Shell.OpenPath(path)
		}()
	}
	s.Notify(s.T("已调用系统默认程序打开", "Opened with default app"))
}

// RevealOutputFile highlights a finished media file in Finder / Explorer.
func (s *AppState) RevealOutputFile(path string) {
	if path == "" {
		return
	}
	if s.nativeRuntime {
		go func() {
			mygo.Shell.ShowItemInFolder(path)
		}()
	}
	s.Notify(s.T("已在文件夹中定位输出文件", "Revealed output file in folder"))
}

// handleActiveChange manages Power.KeepAwake and completion system notifications on the UI thread.
func (s *AppState) handleActiveChange(running, completed, failed int) {
	s.powerMu.Lock()
	prev := s.lastRunning
	s.lastRunning = running
	releaseFn := s.releaseKeepAwake
	if running > 0 && releaseFn == nil && s.nativeRuntime && s.KeepAwakeEnabled.Get() {
		s.releaseKeepAwake = mygo.Power.KeepAwake("FF Intelligent media processing", false)
		s.KeepAwakeActive.Set(true)
	} else if running == 0 && releaseFn != nil {
		s.releaseKeepAwake = nil
		s.powerMu.Unlock()
		releaseFn()
		s.KeepAwakeActive.Set(false)
		goto notifyCheck
	}
	s.powerMu.Unlock()

notifyCheck:
	if prev > 0 && running == 0 && s.nativeRuntime && s.NotifyOnDone.Get() {
		title := s.T("FF Intelligent 队列处理完成", "FF Intelligent Queue Finished")
		body := fmt.Sprintf(s.T("已完成 %d 个任务，失败 %d 个。", "Completed %d tasks, %d failed."), completed, failed)
		go func() {
			_ = mygo.NewNotification(mygo.NotificationOptions{
				Title: title,
				Body:  body,
			}).Show()
		}()
	}
}

// Notify displays a native MyGo toast message.
func (s *AppState) Notify(msg string) {
	if msg == "" || s.uiCtx == nil {
		return
	}
	s.uiCtx.Toast(msg)
}

// NotifyError displays a native MyGo danger-styled toast message.
func (s *AppState) NotifyError(msg string) {
	if msg == "" || s.uiCtx == nil {
		return
	}
	s.uiCtx.AddToast(ui.Toast{Title: msg, Type: "error"})
}

// NotifyAction displays a native MyGo toast message with an action button.
func (s *AppState) NotifyAction(msg, actionLabel string, fn func()) {
	if msg == "" || s.uiCtx == nil {
		return
	}
	s.uiCtx.ToastAction(msg, actionLabel, fn)
}

// TaskProgressSignal returns (or lazily creates) the isolated progress signal for taskID.
// Must be called on the UI thread.
func (s *AppState) TaskProgressSignal(taskID string, initial model.TaskProgress) *ui.Signal[model.TaskProgress] {
	s.progressMu.Lock()
	defer s.progressMu.Unlock()
	if sig, ok := s.progressSignals[taskID]; ok {
		return sig
	}
	sig := ui.NewSignal(initial)
	s.progressSignals[taskID] = sig
	return sig
}

// UpdateTaskProgress updates only the target task's progress signal without bumping global Revision.
// Must be called on the UI thread.
func (s *AppState) UpdateTaskProgress(taskID string, p model.TaskProgress) {
	s.progressMu.Lock()
	sig, ok := s.progressSignals[taskID]
	if !ok {
		sig = ui.NewSignal(p)
		s.progressSignals[taskID] = sig
		s.progressMu.Unlock()
		return
	}
	s.progressMu.Unlock()
	sig.Set(p)
}

// PruneProgressSignals removes progress signals for tasks no longer in the queue.
func (s *AppState) PruneProgressSignals() {
	active := make(map[string]struct{})
	for _, t := range s.Queue.List() {
		active[t.ID] = struct{}{}
	}
	s.progressMu.Lock()
	for id := range s.progressSignals {
		if _, ok := active[id]; !ok {
			delete(s.progressSignals, id)
		}
	}
	s.progressMu.Unlock()
}

// Bump triggers reactive re-render of queue/status views on structural or state-transition changes.
// Must be called on the UI thread.
func (s *AppState) Bump() {
	s.PruneProgressSignals()
	s.Revision.Update(func(v int) int { return v + 1 })
}

// T returns localized text based on the active Language signal.
func (s *AppState) T(zh, en string) string {
	if s.Language.Get() == "en-US" {
		return en
	}
	return zh
}

// ApplyTheme applies Light/Dark/System appearance to MyGo when running in a native event loop.
func (s *AppState) ApplyTheme(mode string) {
	s.Theme.Set(mode)
	if !s.nativeRuntime {
		return
	}
	switch mode {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// RefreshDoctor probes FFmpeg/ffprobe/auto-editor and updates both the concise top-bar status and the full Settings summary.
func (s *AppState) RefreshDoctor() {
	rep := ffmpeg.Doctor(context.Background(), s.FFmpegPath.Get(), s.FFprobePath.Get(), s.AutoEditorPath.Get())

	// Concise top-bar status (no raw file paths or verbose lists)
	var shortParts []string
	if rep.FFmpeg.Found {
		shortParts = append(shortParts, "FFmpeg "+rep.FFmpeg.Version)
		if len(rep.HWEncoders) > 0 {
			shortParts = append(shortParts, fmt.Sprintf(s.T("硬件加速就绪 (%d)", "HW Accel Ready (%d)"), len(rep.HWEncoders)))
		} else {
			shortParts = append(shortParts, s.T("软件编码就绪", "CPU Ready"))
		}
	} else {
		shortParts = append(shortParts, s.T("未检测到 FFmpeg（点击前往设置）", "FFmpeg not found (open Settings)"))
	}
	s.DoctorShortSummary.Set(strings.Join(shortParts, " · "))

	// Complete multi-line environment report for the Settings page
	var lines []string
	if rep.FFmpeg.Found {
		lines = append(lines, fmt.Sprintf("FFmpeg:      %s (%s)", rep.FFmpeg.Version, rep.FFmpeg.Path))
	} else {
		lines = append(lines, s.T("FFmpeg:      未找到（请配置路径或安装 FFmpeg）", "FFmpeg:      Not found"))
	}
	if rep.FFprobe.Found {
		lines = append(lines, fmt.Sprintf("FFprobe:     %s (%s)", rep.FFprobe.Version, rep.FFprobe.Path))
	} else {
		lines = append(lines, s.T("FFprobe:     未找到", "FFprobe:     Not found"))
	}
	if len(rep.HWEncoders) > 0 {
		lines = append(lines, s.T("硬件编码器:  ", "HW Encoders: ")+strings.Join(rep.HWEncoders, ", "))
	} else {
		lines = append(lines, s.T("硬件编码器:  未检测到（将使用 CPU 编码）", "HW Encoders: None detected (CPU fallback)"))
	}
	if rep.AutoEditor.Found {
		lines = append(lines, fmt.Sprintf("Auto-Editor: %s (%s)", rep.AutoEditor.Version, rep.AutoEditor.Path))
	} else {
		lines = append(lines, s.T("Auto-Editor: 未安装（可选，用于智能剪辑）", "Auto-Editor: Not installed (optional)"))
	}
	s.DoctorSummary.Set(strings.Join(lines, "\n"))
}

// RefreshDiagnostics samples Go runtime memory & goroutine stats for the Settings diagnostics card.
func (s *AppState) RefreshDiagnostics() {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	heapMB := float64(ms.HeapAlloc) / (1024 * 1024)
	sysMB := float64(ms.Sys) / (1024 * 1024)
	s.DiagSummary.Set(fmt.Sprintf(
		s.T("HeapAlloc %.1f MB · Sys %.1f MB · Goroutines %d · GC %d 次", "HeapAlloc %.1f MB · Sys %.1f MB · Goroutines %d · GC %d"),
		heapMB, sysMB, runtime.NumGoroutine(), ms.NumGC,
	))
}

// ExportHeapProfile writes a Go heap pprof snapshot to os.TempDir() and notifies with a Reveal action.
func (s *AppState) ExportHeapProfile() string {
	runtime.GC()
	outPath := filepath.Join(os.TempDir(), fmt.Sprintf("ff-intelligent-heap-%s.pprof", time.Now().Format("20060102-150405")))
	f, err := os.Create(outPath)
	if err != nil {
		s.NotifyError(s.T("导出 Heap 快照失败: ", "Failed to export heap profile: ") + err.Error())
		return ""
	}
	defer f.Close()
	if err := pprof.WriteHeapProfile(f); err != nil {
		s.NotifyError(s.T("写入 Heap 快照失败: ", "Failed to write heap profile: ") + err.Error())
		return ""
	}
	s.LastProfilePath.Set(outPath)
	s.RefreshDiagnostics()
	s.NotifyAction(
		s.T("已导出 Heap 快照: ", "Exported heap profile: ")+filepath.Base(outPath),
		s.T("定位文件", "Reveal"),
		func() { s.RevealOutputFile(outPath) },
	)
	return outPath
}

// ExportGoroutineProfile writes a human-readable goroutine stack dump to os.TempDir() and notifies with a Reveal action.
func (s *AppState) ExportGoroutineProfile() string {
	outPath := filepath.Join(os.TempDir(), fmt.Sprintf("ff-intelligent-goroutines-%s.txt", time.Now().Format("20060102-150405")))
	f, err := os.Create(outPath)
	if err != nil {
		s.NotifyError(s.T("导出 Goroutine 堆栈失败: ", "Failed to export goroutine dump: ") + err.Error())
		return ""
	}
	defer f.Close()
	if p := pprof.Lookup("goroutine"); p != nil {
		if err := p.WriteTo(f, 2); err != nil {
			s.NotifyError(s.T("写入 Goroutine 堆栈失败: ", "Failed to write goroutine dump: ") + err.Error())
			return ""
		}
	}
	s.LastProfilePath.Set(outPath)
	s.RefreshDiagnostics()
	s.NotifyAction(
		s.T("已导出 Goroutine 堆栈: ", "Exported goroutine dump: ")+filepath.Base(outPath),
		s.T("定位文件", "Reveal"),
		func() { s.RevealOutputFile(outPath) },
	)
	return outPath
}

// OnVideoCodecChange syncs dependent transcode fields when the user picks a video encoder.
func (s *AppState) OnVideoCodecChange(codec string) {
	c := strings.ToLower(strings.TrimSpace(codec))
	if c == "copy" || c == "none" {
		s.QualityMode.Set("")
		s.QualityValue.Set("")
		s.SpeedPreset.Set("")
		s.Resolution.Set("")
		s.Framerate.Set("")
		s.VideoBitrate.Set("")
		s.PixelFormat.Set("")
		s.MaxBitrate.Set("")
		s.Bufsize.Set("")
		return
	}
	if spec, ok := ffmpeg.GetVideoCodecSpec(c); ok {
		s.QualityMode.Set(spec.DefaultQualityMode)
		s.QualityValue.Set(spec.DefaultQualityValue)
		s.SpeedPreset.Set(spec.DefaultPreset)
		if spec.DefaultQualityMode != "" {
			s.VideoBitrate.Set("")
		}
		return
	}
	if mode, val := recommendedQualityForCodec(c); mode != "" {
		s.QualityMode.Set(mode)
		s.QualityValue.Set(val)
	}
}

// OnAudioCodecChange clears audio bitrate when switching to lossless, copy, or none.
func (s *AppState) OnAudioCodecChange(codec string) {
	c := strings.ToLower(strings.TrimSpace(codec))
	if c == "copy" || c == "none" || ffmpeg.IsLosslessAudioCodec(c) {
		s.AudioBitrate.Set("")
	} else if strings.TrimSpace(s.AudioBitrate.Get()) == "" {
		s.AudioBitrate.Set("192k")
	}
}

// OnOutputExtChange reconciles obvious container vs codec conflicts when user switches output format.
func (s *AppState) OnOutputExtChange(ext string) {
	e := strings.ToLower(strings.TrimSpace(ext))
	switch {
	case e == ".webm":
		vc := strings.ToLower(strings.TrimSpace(s.VideoCodec.Get()))
		if vc != "" && vc != "copy" && vc != "none" && !strings.Contains(vc, "vp") && !strings.Contains(vc, "av1") {
			s.VideoCodec.Set("libvpx-vp9")
			s.OnVideoCodecChange("libvpx-vp9")
		}
		ac := strings.ToLower(strings.TrimSpace(s.AudioCodec.Get()))
		if ac != "" && ac != "copy" && ac != "none" && !strings.Contains(ac, "opus") && !strings.Contains(ac, "vorbis") {
			s.AudioCodec.Set("libopus")
			s.OnAudioCodecChange("libopus")
		}
	case e == ".gif":
		s.VideoCodec.Set("")
		s.QualityMode.Set("")
		s.QualityValue.Set("")
		s.SpeedPreset.Set("")
		s.AudioCodec.Set("none")
		s.OnAudioCodecChange("none")
	case ffmpeg.IsAudioOnlyExtension(e):
		s.VideoCodec.Set("none")
		s.OnVideoCodecChange("none")
		if e == ".flac" {
			s.AudioCodec.Set("flac")
			s.OnAudioCodecChange("flac")
		} else if e == ".mp3" {
			s.AudioCodec.Set("libmp3lame")
			s.OnAudioCodecChange("libmp3lame")
		}
	}
}

// OnQualityModeChange clears VideoBitrate when enabling constant quality to avoid rate-control conflict.
func (s *AppState) OnQualityModeChange(mode string) {
	if strings.TrimSpace(mode) != "" {
		s.VideoBitrate.Set("")
	}
}

// OnVideoBitrateChange clears QualityMode/QualityValue when choosing an explicit target video bitrate.
func (s *AppState) OnVideoBitrateChange(br string) {
	if strings.TrimSpace(br) != "" {
		s.QualityMode.Set("")
		s.QualityValue.Set("")
	}
}

// OnAspectConvertChange clears mutually exclusive filters (rotate, crop, watermark) when aspect convert is active.
func (s *AppState) OnAspectConvertChange(mode string) {
	if strings.TrimSpace(mode) != "" {
		s.Rotate.Set("")
		s.Crop.Set("")
		s.WatermarkPath.Set("")
		if strings.TrimSpace(s.TargetResolution.Get()) == "" {
			if strings.HasPrefix(mode, "H2V") {
				s.TargetResolution.Set("1080x1920")
			} else if strings.HasPrefix(mode, "V2H") {
				s.TargetResolution.Set("1920x1080")
			}
		}
	}
}

// OnRotateChange clears mutually exclusive AspectConvert when rotation is selected.
func (s *AppState) OnRotateChange(rot string) {
	if strings.TrimSpace(rot) != "" {
		s.AspectConvert.Set("")
	}
}

// EnableQuickRemux switches both video and audio streams to lossless copy.
func (s *AppState) EnableQuickRemux() {
	s.VideoCodec.Set("copy")
	s.AudioCodec.Set("copy")
	s.OnVideoCodecChange("copy")
	s.OnAudioCodecChange("copy")
	s.Notify(s.T("已切换为无损换封装模式 (-c:v copy -c:a copy)", "Switched to lossless Remux mode (-c copy)"))
}

// LoadConfigIntoSignals populates transcode, filter, and clip signals from a TaskConfig snapshot.
func (s *AppState) LoadConfigIntoSignals(cfg model.TaskConfig) {
	tc := cfg.Transcode
	s.VideoCodec.Set(tc.VideoCodec)
	s.AudioCodec.Set(tc.AudioCodec)
	s.QualityMode.Set(tc.QualityMode)
	if tc.QualityValue > 0 {
		s.QualityValue.Set(strconv.Itoa(tc.QualityValue))
	} else {
		s.QualityValue.Set("")
	}
	s.SpeedPreset.Set(tc.Preset)
	s.Resolution.Set(tc.Resolution)
	s.Framerate.Set(tc.Framerate)
	s.VideoBitrate.Set(tc.VideoBitrate)
	s.AudioBitrate.Set(tc.AudioBitrate)
	s.PixelFormat.Set(tc.PixelFormat)
	s.MaxBitrate.Set(tc.MaxBitrate)
	s.Bufsize.Set(tc.Bufsize)
	s.StripMetadata.Set(tc.StripMetadata)
	s.NoUpscale.Set(tc.NoUpscale)
	if tc.OutputExtension != "" {
		s.OutputExtension.Set(tc.OutputExtension)
	}

	f := cfg.Filters
	s.Rotate.Set(f.Rotate)
	s.Crop.Set(f.Crop)
	s.WatermarkPath.Set(f.WatermarkPath)
	if f.WatermarkPosition != "" {
		s.WatermarkPosition.Set(f.WatermarkPosition)
	}
	s.WatermarkMargin.Set(strconv.Itoa(f.WatermarkMargin))
	s.Volume.Set(f.Volume)
	s.Speed.Set(f.Speed)
	s.AudioNormalize.Set(f.AudioNormalize)
	if f.TargetLoudness != 0 {
		s.TargetLoudness.Set(strconv.Itoa(f.TargetLoudness))
	}
	if f.TruePeak != 0 {
		s.TruePeak.Set(strconv.Itoa(f.TruePeak))
	}
	if f.LRA != 0 {
		s.LRA.Set(strconv.Itoa(f.LRA))
	}
	s.AspectConvert.Set(f.AspectConvert)
	s.TargetResolution.Set(f.TargetResolution)
	s.BgImagePath.Set(f.BgImagePath)

	if cfg.Clip != nil && (strings.TrimSpace(cfg.Clip.StartTime) != "" || strings.TrimSpace(cfg.Clip.EndTimeOrDuration) != "") {
		s.ClipEnabled.Set(true)
		if cfg.Clip.ClipMode != "" {
			s.ClipMode.Set(cfg.Clip.ClipMode)
		}
		s.ClipStart.Set(cfg.Clip.StartTime)
		s.ClipEnd.Set(cfg.Clip.EndTimeOrDuration)
		s.ClipUseCopy.Set(cfg.Clip.UseCopyCodec)
	} else {
		s.ClipEnabled.Set(false)
		s.ClipStart.Set("")
		s.ClipEnd.Set("")
	}
}

// EditTaskConfig enters per-task independent config editing mode for taskID, preserving the global config snapshot.
func (s *AppState) EditTaskConfig(taskID string) bool {
	task, ok := s.Queue.Get(taskID)
	if !ok {
		return false
	}
	if s.EditingConfigTaskID.Peek() == "" {
		snap := s.CurrentConfig()
		s.savedGlobalConfig = &snap
	}
	s.EditingConfigTaskID.Set(taskID)
	if task.HasCustomConfig {
		s.LoadConfigIntoSignals(task.Config)
	} else if s.savedGlobalConfig != nil {
		base := *s.savedGlobalConfig
		if task.HasCustomClip && task.Config.Clip != nil {
			clipCopy := *task.Config.Clip
			base.Clip = &clipCopy
		}
		s.LoadConfigIntoSignals(base)
	}
	s.Page.Set("config")
	s.ConfigTab.Set("transcode")
	return true
}

// SaveEditingTaskConfig persists the current form signals as an independent config on the edited task and restores global signals.
func (s *AppState) SaveEditingTaskConfig() bool {
	tid := s.EditingConfigTaskID.Peek()
	if tid == "" {
		return false
	}
	task, ok := s.Queue.Get(tid)
	if !ok {
		s.CancelEditingTaskConfig()
		return false
	}
	cfg := s.CurrentConfig()
	task.Config = cfg
	task.HasCustomConfig = true
	task.HasCustomClip = cfg.Clip != nil
	if s.savedGlobalConfig != nil {
		s.LoadConfigIntoSignals(*s.savedGlobalConfig)
		s.savedGlobalConfig = nil
	}
	s.EditingConfigTaskID.Set("")
	s.Bump()
	s.Notify(fmt.Sprintf(s.T("已为 %s 保存独立配置", "Saved independent config for %s"), task.FileName))
	s.Page.Set("queue")
	return true
}

// CancelEditingTaskConfig exits per-task editing mode and restores the global config signals.
func (s *AppState) CancelEditingTaskConfig() {
	if s.savedGlobalConfig != nil {
		s.LoadConfigIntoSignals(*s.savedGlobalConfig)
		s.savedGlobalConfig = nil
	}
	s.EditingConfigTaskID.Set("")
}

// ClearTaskCustomConfig resets a task back to inheriting the global configuration.
func (s *AppState) ClearTaskCustomConfig(taskID string) bool {
	task, ok := s.Queue.Get(taskID)
	if !ok {
		return false
	}
	task.HasCustomConfig = false
	task.HasCustomClip = false
	task.Config.Clip = nil
	if s.EditingConfigTaskID.Peek() == taskID {
		s.CancelEditingTaskConfig()
	}
	s.Bump()
	s.Notify(fmt.Sprintf(s.T("已恢复 %s 使用全局配置", "Restored global config for %s"), task.FileName))
	return true
}

// ApplyPreset loads a preset's TaskConfig into the active UI signals.
func (s *AppState) ApplyPreset(id string) {
	p, err := preset.Get(id)
	if err != nil {
		return
	}
	s.SelectedPreset.Set(id)
	s.ConfirmDeletePreset.Set(false)
	tc := p.Config.Transcode
	s.VideoCodec.Set(tc.VideoCodec)
	s.AudioCodec.Set(tc.AudioCodec)
	s.QualityMode.Set(tc.QualityMode)
	if tc.QualityValue > 0 {
		s.QualityValue.Set(strconv.Itoa(tc.QualityValue))
	} else {
		s.QualityValue.Set("")
	}
	s.SpeedPreset.Set(tc.Preset)
	s.Resolution.Set(tc.Resolution)
	s.Framerate.Set(tc.Framerate)
	s.VideoBitrate.Set(tc.VideoBitrate)
	s.AudioBitrate.Set(tc.AudioBitrate)
	s.PixelFormat.Set(tc.PixelFormat)
	s.MaxBitrate.Set(tc.MaxBitrate)
	s.Bufsize.Set(tc.Bufsize)
	s.StripMetadata.Set(tc.StripMetadata)
	s.NoUpscale.Set(tc.NoUpscale)
	if tc.OutputExtension != "" {
		s.OutputExtension.Set(tc.OutputExtension)
	}
	s.Notify(s.T("已应用预设: ", "Applied preset: ") + p.Name)
}

// SaveCurrentPreset persists the current Transcode/Filter/Clip config as a custom user preset.
func (s *AppState) SaveCurrentPreset() {
	name := strings.TrimSpace(s.NewPresetName.Get())
	if name == "" {
		s.Notify(s.T("请输入预设名称", "Please enter a preset name"))
		return
	}
	id := fmt.Sprintf("custom-%d", time.Now().UnixMilli())
	p := model.Preset{
		ID:          id,
		Name:        name,
		Description: strings.TrimSpace(s.NewPresetDesc.Get()),
		Config:      s.CurrentConfig(),
		IsDefault:   false,
	}
	if err := preset.Save(p); err != nil {
		s.Notify(s.T("保存预设失败: ", "Failed to save preset: ") + err.Error())
		return
	}
	s.SelectedPreset.Set(id)
	s.NewPresetName.Set("")
	s.NewPresetDesc.Set("")
	s.ShowSavePreset.Set(false)
	s.PresetRevision.Update(func(v int) int { return v + 1 })
	s.Notify(s.T("已保存自定义预设: ", "Saved custom preset: ") + name)
}

// DeleteSelectedPreset deletes the currently selected custom preset (protects built-ins).
func (s *AppState) DeleteSelectedPreset() {
	id := s.SelectedPreset.Get()
	if err := preset.Delete(id); err != nil {
		s.Notify(s.T("无法删除预设: ", "Cannot delete preset: ") + err.Error())
		s.ConfirmDeletePreset.Set(false)
		return
	}
	s.ConfirmDeletePreset.Set(false)
	s.SelectedPreset.Set("builtin-h264-balanced")
	s.PresetRevision.Update(func(v int) int { return v + 1 })
	s.Notify(s.T("已删除自定义预设", "Deleted custom preset"))
}

// CalculateTargetBitrate computes recommended video bitrate from TargetSizeMB and duration.
func (s *AppState) CalculateTargetBitrate() {
	mb, err := strconv.ParseFloat(strings.TrimSpace(s.TargetSizeMB.Get()), 64)
	if err != nil || mb <= 0 {
		s.Notify(s.T("请输入有效的目标体积 (MB)", "Enter a valid target size in MB"))
		return
	}
	dur, err := strconv.ParseFloat(strings.TrimSpace(s.CalcDurationSec.Get()), 64)
	if err != nil || dur <= 0 {
		// Fall back to first queued task with a known duration
		for _, t := range s.Queue.List() {
			if t.DurationSeconds > 0 {
				dur = t.DurationSeconds
				s.CalcDurationSec.Set(fmt.Sprintf("%.1f", dur))
				break
			}
		}
	}
	if dur <= 0 {
		s.Notify(s.T("请输入视频时长（秒）或先导入文件到队列", "Enter duration (seconds) or import a file first"))
		return
	}

	audioKbps := parseBitrateKbps(s.AudioBitrate.Get())
	if strings.EqualFold(strings.TrimSpace(s.AudioCodec.Get()), "none") {
		audioKbps = 0
	} else if audioKbps == 0 {
		audioKbps = 128
	}

	// Reserve 5% container muxing overhead so output stays safely under the target cap.
	totalKbps := (mb * 8192.0 * 0.95) / dur
	videoKbps := int(totalKbps - audioKbps)
	if videoKbps < 100 {
		videoKbps = 100
	}
	val := fmt.Sprintf("%dk", videoKbps)
	s.CalcBitrateValue.Set(val)
	s.CalcResultText.Set(fmt.Sprintf(
		s.T("目标 %.1f MB / %.1fs（音频 %.0fk，含 5%% 封装余量）→ 推荐视频码率 %s", "Target %.1f MB / %.1fs (audio %.0fk, 5%% overhead) → Video bitrate %s"),
		mb, dur, audioKbps, val,
	))
}

// ApplyCalculatedBitrate writes the calculated bitrate into VideoBitrate and clears CRF/CQ mode.
func (s *AppState) ApplyCalculatedBitrate() {
	val := strings.TrimSpace(s.CalcBitrateValue.Get())
	if val == "" {
		s.CalculateTargetBitrate()
		val = strings.TrimSpace(s.CalcBitrateValue.Get())
	}
	if val == "" {
		return
	}
	s.VideoBitrate.Set(val)
	s.QualityMode.Set("")
	s.QualityValue.Set("")
	s.Notify(s.T("已应用反算视频码率: ", "Applied calculated video bitrate: ") + val)
}

func parseBitrateKbps(raw string) float64 {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return 0
	}
	mult := 1.0
	switch {
	case strings.HasSuffix(raw, "m"):
		mult = 1000.0
		raw = strings.TrimSuffix(raw, "m")
	case strings.HasSuffix(raw, "k"):
		raw = strings.TrimSuffix(raw, "k")
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v < 0 {
		return 0
	}
	return v * mult
}

// RunPreviewClip encodes a 15-second preview sample using the active config and opens it.
func (s *AppState) RunPreviewClip(samplePath string) {
	if s.PreviewRunning.Get() {
		return
	}
	if strings.TrimSpace(samplePath) == "" {
		for _, t := range s.Queue.List() {
			if t.FilePath != "" {
				samplePath = t.FilePath
				break
			}
		}
	}
	if strings.TrimSpace(samplePath) == "" {
		s.Notify(s.T("请先导入至少一个媒体文件或手动选择试压样本", "Import a media file or pick a sample file first"))
		return
	}

	ffBin, _ := ffmpeg.ResolveBinary("ffmpeg", s.FFmpegPath.Get())
	if ffBin == "" {
		s.Notify(s.T("未找到 FFmpeg 可执行文件", "FFmpeg binary not found"))
		return
	}

	cfg := s.CurrentConfig()
	ext := cfg.Transcode.OutputExtension
	if ext == "" {
		ext = ".mp4"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	cfg.Clip = &model.ClipConfig{
		ClipMode:          "cut",
		StartTime:         "0:00:00.000",
		EndTimeOrDuration: "0:00:15.000",
		UseCopyCodec:      strings.EqualFold(cfg.Transcode.VideoCodec, "copy"),
	}

	outPath := filepath.Join(os.TempDir(), fmt.Sprintf("ff-intelligent-preview-%d%s", time.Now().Unix(), ext))
	build, buildErr := ffmpeg.BuildCommandWithDuration(ffBin, samplePath, outPath, cfg, 0, false)
	if buildErr != nil {
		s.Notify(s.T("试压配置校验失败: ", "Preview validation failed: ") + buildErr.Error())
		return
	}

	s.PreviewRunning.Set(true)
	s.Notify(s.T("正在后台试压 15 秒样片…", "Encoding 15s preview sample..."))

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		_, runErr := runner.RunSingle(ctx, build, 15, nil)
		s.PostUI(func() {
			s.PreviewRunning.Set(false)
			if runErr != nil {
				s.Notify(s.T("15 秒试压失败: ", "15s preview failed: ") + runErr.Error())
				return
			}
			s.PreviewLastPath.Set(outPath)
			s.OpenOutputFile(outPath)
			s.Notify(s.T("15 秒试压完成，已打开样片", "15s preview ready and opened"))
		})
	}()
}

// ProbeResult returns the latest DetailedMediaInfo snapshot safely.
func (s *AppState) ProbeResult() *ffmpeg.DetailedMediaInfo {
	s.probeMu.RLock()
	defer s.probeMu.RUnlock()
	return s.probeResult
}

// InspectFile runs ffprobe on path asynchronously and populates the Media Inspector panel.
func (s *AppState) InspectFile(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	s.ProbePath.Set(path)
	s.ProbeError.Set("")
	fpBin, _ := ffmpeg.ResolveBinary("ffprobe", s.FFprobePath.Get())
	if fpBin == "" {
		s.ProbeError.Set(s.T("未找到 ffprobe 可执行文件", "ffprobe binary not found"))
		return
	}
	s.ProbeLoading.Set(true)
	go func() {
		det, err := ffmpeg.ProbeDetailed(context.Background(), fpBin, path)
		s.PostUI(func() {
			s.ProbeLoading.Set(false)
			if err != nil {
				s.ProbeError.Set(err.Error())
				return
			}
			s.probeMu.Lock()
			s.probeResult = &det
			s.probeMu.Unlock()
			s.ProbeRevision.Update(func(v int) int { return v + 1 })
			if det.Summary.DurationSeconds > 0 {
				s.CalcDurationSec.Set(fmt.Sprintf("%.1f", det.Summary.DurationSeconds))
			}
			s.Notify(s.T("已完成媒体流探测", "Media probe completed"))
		})
	}()
}

// ToggleTaskSelected toggles a task ID in SelectedTaskIDs.
func (s *AppState) ToggleTaskSelected(id string) {
	cur := append([]string(nil), s.SelectedTaskIDs.Get()...)
	if idx := slices.Index(cur, id); idx >= 0 {
		cur = append(cur[:idx], cur[idx+1:]...)
	} else {
		cur = append(cur, id)
	}
	s.SelectedTaskIDs.Set(cur)
}

// IsTaskSelected reports whether id is currently checked for batch operations.
func (s *AppState) IsTaskSelected(id string) bool {
	return slices.Contains(s.SelectedTaskIDs.Get(), id)
}

// ClearTaskSelection unchecks all selected tasks.
func (s *AppState) ClearTaskSelection() {
	s.SelectedTaskIDs.Set([]string{})
}

// BatchStartSelected starts all selected pending tasks with current config.
func (s *AppState) BatchStartSelected() {
	ids := s.SelectedTaskIDs.Get()
	cfg := s.CurrentConfig()
	started := 0
	for _, id := range ids {
		if t, ok := s.Queue.Get(id); ok && t.State == model.StatePending {
			if err := s.Manager.StartTask(id, cfg); err == nil {
				started++
			}
		}
	}
	s.ClearTaskSelection()
	s.Notify(fmt.Sprintf(s.T("已启动 %d 个选中任务", "Started %d selected tasks"), started))
}

// BatchApplyConfigSelected updates the pending TaskConfig of all selected pending tasks.
func (s *AppState) BatchApplyConfigSelected() {
	ids := s.SelectedTaskIDs.Get()
	cfg := s.CurrentConfig()
	updated := 0
	for _, id := range ids {
		if t, ok := s.Queue.Get(id); ok && t.State == model.StatePending {
			t.Config = cfg
			updated++
		}
	}
	s.Bump()
	s.Notify(fmt.Sprintf(s.T("已将当前配置套用到 %d 个等待任务", "Applied config to %d pending tasks"), updated))
}

// BatchRemoveSelected removes all selected non-running tasks.
func (s *AppState) BatchRemoveSelected() {
	ids := append([]string(nil), s.SelectedTaskIDs.Get()...)
	removed := 0
	for _, id := range ids {
		if t, ok := s.Queue.Get(id); ok && t.State != model.StateRunning {
			if err := s.Queue.Remove(id); err == nil {
				removed++
			}
		}
	}
	s.ClearTaskSelection()
	s.Bump()
	s.Notify(fmt.Sprintf(s.T("已移除 %d 个选中任务", "Removed %d selected tasks"), removed))
}

// CurrentConfig assembles a TaskConfig snapshot from all active transcode/filter/clip signals.
func (s *AppState) CurrentConfig() model.TaskConfig {
	qv, _ := strconv.Atoi(strings.TrimSpace(s.QualityValue.Get()))
	wmMargin, _ := strconv.Atoi(strings.TrimSpace(s.WatermarkMargin.Get()))
	loud, err := strconv.Atoi(strings.TrimSpace(s.TargetLoudness.Get()))
	if err != nil {
		loud = -16
	}
	tp, err := strconv.Atoi(strings.TrimSpace(s.TruePeak.Get()))
	if err != nil {
		tp = -1
	}
	lra, err := strconv.Atoi(strings.TrimSpace(s.LRA.Get()))
	if err != nil {
		lra = 11
	}

	cfg := model.TaskConfig{
		OutputDir: strings.TrimSpace(s.DefaultOutputDir.Get()),
		Transcode: model.TranscodeConfig{
			VideoCodec:      strings.TrimSpace(s.VideoCodec.Get()),
			AudioCodec:      strings.TrimSpace(s.AudioCodec.Get()),
			VideoBitrate:    strings.TrimSpace(s.VideoBitrate.Get()),
			AudioBitrate:    strings.TrimSpace(s.AudioBitrate.Get()),
			Resolution:      strings.TrimSpace(s.Resolution.Get()),
			Framerate:       strings.TrimSpace(s.Framerate.Get()),
			OutputExtension: strings.TrimSpace(s.OutputExtension.Get()),
			QualityMode:     strings.TrimSpace(s.QualityMode.Get()),
			QualityValue:    qv,
			Preset:          strings.TrimSpace(s.SpeedPreset.Get()),
			PixelFormat:     strings.TrimSpace(s.PixelFormat.Get()),
			MaxBitrate:      strings.TrimSpace(s.MaxBitrate.Get()),
			Bufsize:         strings.TrimSpace(s.Bufsize.Get()),
			StripMetadata:   s.StripMetadata.Get(),
			NoUpscale:       s.NoUpscale.Get(),
		},
		Filters: model.FilterConfig{
			Rotate:            strings.TrimSpace(s.Rotate.Get()),
			Crop:              strings.TrimSpace(s.Crop.Get()),
			WatermarkPath:     strings.TrimSpace(s.WatermarkPath.Get()),
			WatermarkPosition: strings.TrimSpace(s.WatermarkPosition.Get()),
			WatermarkMargin:   wmMargin,
			Volume:            strings.TrimSpace(s.Volume.Get()),
			Speed:             strings.TrimSpace(s.Speed.Get()),
			AudioNormalize:    s.AudioNormalize.Get(),
			TargetLoudness:    loud,
			TruePeak:          tp,
			LRA:               lra,
			AspectConvert:     strings.TrimSpace(s.AspectConvert.Get()),
			TargetResolution:  strings.TrimSpace(s.TargetResolution.Get()),
			BgImagePath:       strings.TrimSpace(s.BgImagePath.Get()),
		},
	}

	if s.ClipEnabled.Get() && (strings.TrimSpace(s.ClipStart.Get()) != "" || strings.TrimSpace(s.ClipEnd.Get()) != "") {
		cfg.Clip = &model.ClipConfig{
			ClipMode:          s.ClipMode.Get(),
			StartTime:         strings.TrimSpace(s.ClipStart.Get()),
			EndTimeOrDuration: strings.TrimSpace(s.ClipEnd.Get()),
			UseCopyCodec:      s.ClipUseCopy.Get(),
		}
	}
	return cfg
}

// CurrentAutoEditorParams assembles autoeditor.Params from AutoCut page signals.
func (s *AppState) CurrentAutoEditorParams() autoeditor.Params {
	fast := s.ACFaststart.Get()
	return autoeditor.Params{
		Edit:       strings.TrimSpace(s.ACEditMethod.Get()),
		Threshold:  strings.TrimSpace(s.ACThreshold.Get()),
		Margin:     strings.TrimSpace(s.ACMargin.Get()),
		WhenSilent: strings.TrimSpace(s.ACWhenSilent.Get()),
		WhenNormal: strings.TrimSpace(s.ACWhenNormal.Get()),
		VideoCodec: strings.TrimSpace(s.ACVideoCodec.Get()),
		AudioCodec: strings.TrimSpace(s.ACAudioCodec.Get()),
		CRF:        strings.TrimSpace(s.ACCRF.Get()),
		FrameRate:  strings.TrimSpace(s.ACFrameRate.Get()),
		Resolution: strings.TrimSpace(s.ACResolution.Get()),
		Faststart:  &fast,
		NoCache:    s.ACNoCache.Get(),
	}
}

// AddFiles appends files to the queue and probes their duration asynchronously.
// Must be called on the UI main thread.
func (s *AppState) AddFiles(files []string) {
	cfg := s.CurrentConfig()
	fpBin, _ := ffmpeg.ResolveBinary("ffprobe", s.FFprobePath.Get())
	added := 0
	for _, f := range files {
		if strings.TrimSpace(f) == "" {
			continue
		}
		t := s.Queue.Add(f, cfg)
		added++
		if fpBin != "" {
			go func(task *model.Task, path string) {
				if info, err := ffmpeg.Probe(context.Background(), fpBin, path); err == nil {
					s.PostUI(func() {
						task.DurationSeconds = info.DurationSeconds
						if strings.TrimSpace(s.CalcDurationSec.Get()) == "" && info.DurationSeconds > 0 {
							s.CalcDurationSec.Set(fmt.Sprintf("%.1f", info.DurationSeconds))
						}
						s.Bump()
					})
				}
			}(t, f)
		}
	}
	if added > 0 {
		s.Notify(fmt.Sprintf(s.T("已导入 %d 个文件到队列", "Imported %d files into queue"), added))
	}
	s.Bump()
}

// EnqueueSpecialTask enqueues a Merge / AvsMix / CustomCommand / AutoCut task and switches to the queue page.
func (s *AppState) EnqueueSpecialTask(filePath string, cfg model.TaskConfig, taskType string, toast string) {
	s.Queue.AddTyped(filePath, cfg, taskType)
	s.Notify(toast)
	s.Page.Set("queue")
	s.Bump()
}

// MoveMergeFile shifts a file in MergeFiles up (delta=-1) or down (delta=+1).
func (s *AppState) MoveMergeFile(idx, delta int) {
	files := append([]string(nil), s.MergeFiles.Get()...)
	target := idx + delta
	if idx < 0 || idx >= len(files) || target < 0 || target >= len(files) {
		return
	}
	files[idx], files[target] = files[target], files[idx]
	s.MergeFiles.Set(files)
}

// RemoveMergeFile deletes index idx from MergeFiles.
func (s *AppState) RemoveMergeFile(idx int) {
	files := append([]string(nil), s.MergeFiles.Get()...)
	if idx < 0 || idx >= len(files) {
		return
	}
	files = append(files[:idx], files[idx+1:]...)
	s.MergeFiles.Set(files)
}

// SaveSettings persists settings.json and updates Doctor status.
func (s *AppState) SaveSettings() error {
	workers, err := strconv.Atoi(strings.TrimSpace(s.MaxWorkersText.Get()))
	if err != nil || workers < 1 {
		workers = 2
	}
	if workers > 8 {
		workers = 8
	}
	settings := model.AppSettings{
		MaxWorkers:       workers,
		DefaultOutputDir: strings.TrimSpace(s.DefaultOutputDir.Get()),
		FFmpegPath:       strings.TrimSpace(s.FFmpegPath.Get()),
		FFprobePath:      strings.TrimSpace(s.FFprobePath.Get()),
		AutoEditorPath:   strings.TrimSpace(s.AutoEditorPath.Get()),
		Theme:            s.Theme.Get(),
		Language:         s.Language.Get(),
	}
	if err := config.Save(settings); err != nil {
		s.Notify("保存失败: " + err.Error())
		return err
	}
	s.RefreshDoctor()
	s.Notify(s.T("设置已保存到 settings.json", "Settings saved to settings.json"))
	return nil
}
