package uiapp

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"ff-intelligent-mygo/internal/autoeditor"
	"ff-intelligent-mygo/internal/config"
	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/preset"
	"ff-intelligent-mygo/internal/queue"
	"ff-intelligent-mygo/internal/runner"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// AppState holds reactive signals shared across all 7 native UI pages.
type AppState struct {
	// Navigation & Global
	Page            *ui.Signal[string] // "queue" | "config" | "avsmix" | "merge" | "custom" | "autocut" | "settings"
	ConfigTab       *ui.Signal[string] // "transcode" | "filters" | "clip"
	Language        *ui.Signal[string] // "zh-CN" | "en-US"
	Theme           *ui.Signal[string] // "system" | "light" | "dark"
	ToastMsg        *ui.Signal[string]
	Revision        *ui.Signal[int]
	LogTaskID       *ui.Signal[string]
	DragHover       *ui.Signal[bool]
	KeepAwakeActive *ui.Signal[bool]
	QueueFilter     *ui.Signal[string] // "all" | "pending" | "running" | "completed" | "failed"
	QueueSearch     *ui.Signal[string]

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
	MaxWorkersText   *ui.Signal[string]
	DoctorSummary    *ui.Signal[string]
	KeepAwakeEnabled *ui.Signal[bool]
	NotifyOnDone     *ui.Signal[bool]

	// Preset & Transcode Signals
	SelectedPreset  *ui.Signal[string]
	VideoCodec      *ui.Signal[string]
	AudioCodec      *ui.Signal[string]
	QualityMode     *ui.Signal[string]
	QualityValue    *ui.Signal[string]
	SpeedPreset     *ui.Signal[string]
	Resolution      *ui.Signal[string]
	Framerate       *ui.Signal[string]
	VideoBitrate    *ui.Signal[string]
	AudioBitrate    *ui.Signal[string]
	PixelFormat     *ui.Signal[string]
	OutputExtension *ui.Signal[string]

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

	// Clip Signals
	ClipEnabled *ui.Signal[bool]
	ClipMode    *ui.Signal[string]
	ClipStart   *ui.Signal[string]
	ClipEnd     *ui.Signal[string]
	ClipUseCopy *ui.Signal[bool]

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
		Page:              ui.NewSignal("queue"),
		ConfigTab:         ui.NewSignal("transcode"),
		Language:          ui.NewSignal(lang),
		Theme:             ui.NewSignal(theme),
		ToastMsg:          ui.NewSignal(""),
		Revision:          ui.NewSignal(0),
		LogTaskID:         ui.NewSignal(""),
		DragHover:         ui.NewSignal(false),
		KeepAwakeActive:   ui.NewSignal(false),
		QueueFilter:       ui.NewSignal("all"),
		QueueSearch:       ui.NewSignal(""),
		uiCtx:             ui.Current(),
		Queue:             q,
		FFmpegPath:        ui.NewSignal(settings.FFmpegPath),
		FFprobePath:       ui.NewSignal(settings.FFprobePath),
		AutoEditorPath:    ui.NewSignal(settings.AutoEditorPath),
		DefaultOutputDir:  ui.NewSignal(settings.DefaultOutputDir),
		MaxWorkersText:    ui.NewSignal(strconv.Itoa(settings.MaxWorkers)),
		DoctorSummary:     ui.NewSignal(""),
		KeepAwakeEnabled:  ui.NewSignal(true),
		NotifyOnDone:      ui.NewSignal(true),
		SelectedPreset:    ui.NewSignal("builtin-h264-balanced"),
		VideoCodec:        ui.NewSignal("libx264"),
		AudioCodec:        ui.NewSignal("aac"),
		QualityMode:       ui.NewSignal("crf"),
		QualityValue:      ui.NewSignal("23"),
		SpeedPreset:       ui.NewSignal("medium"),
		Resolution:        ui.NewSignal(""),
		Framerate:         ui.NewSignal(""),
		VideoBitrate:      ui.NewSignal(""),
		AudioBitrate:      ui.NewSignal("192k"),
		PixelFormat:       ui.NewSignal("yuv420p"),
		OutputExtension:   ui.NewSignal(".mp4"),
		Rotate:            ui.NewSignal(""),
		AspectConvert:     ui.NewSignal(""),
		TargetResolution:  ui.NewSignal(""),
		BgImagePath:       ui.NewSignal(""),
		Crop:              ui.NewSignal(""),
		Volume:            ui.NewSignal(""),
		AudioNormalize:    ui.NewSignal(false),
		TargetLoudness:    ui.NewSignal("-16"),
		TruePeak:          ui.NewSignal("-1"),
		LRA:               ui.NewSignal("11"),
		Speed:             ui.NewSignal(""),
		WatermarkPath:     ui.NewSignal(""),
		WatermarkPosition: ui.NewSignal("bottom-right"),
		WatermarkMargin:   ui.NewSignal("10"),
		ClipEnabled:       ui.NewSignal(false),
		ClipMode:          ui.NewSignal("cut"),
		ClipStart:         ui.NewSignal(""),
		ClipEnd:           ui.NewSignal(""),
		ClipUseCopy:       ui.NewSignal(true),
		AvsVideoPath:      ui.NewSignal(""),
		AvsAudioPath:      ui.NewSignal(""),
		AvsSubtitlePath:   ui.NewSignal(""),
		AvsSubtitleMode:   ui.NewSignal("embed"),
		AvsSubtitleLang:   ui.NewSignal("chi"),
		AvsReplaceAudio:   ui.NewSignal(true),
		MergeFiles:        ui.NewSignalFunc([]string{}, slices.Equal[[]string]),
		MergeMode:         ui.NewSignal("ts_concat"),
		MergeTargetRes:    ui.NewSignal(""),
		MergeTargetFPS:    ui.NewSignal(""),
		MergeIntroPath:    ui.NewSignal(""),
		MergeOutroPath:    ui.NewSignal(""),
		CustomInputPath:   ui.NewSignal(""),
		CustomRawArgs:     ui.NewSignal("-c:v libx264 -crf 23 -c:a aac"),
		CustomOutputExt:   ui.NewSignal(".mp4"),
		ACInputPath:       ui.NewSignal(""),
		ACEditMethod:      ui.NewSignal("audio"),
		ACThreshold:       ui.NewSignal("0.04"),
		ACMargin:          ui.NewSignal("0.2s"),
		ACWhenSilent:      ui.NewSignal("cut"),
		ACWhenNormal:      ui.NewSignal("nil"),
		ACVideoCodec:      ui.NewSignal(""),
		ACAudioCodec:      ui.NewSignal(""),
		ACCRF:             ui.NewSignal(""),
		ACFrameRate:       ui.NewSignal(""),
		ACResolution:      ui.NewSignal(""),
		ACFaststart:       ui.NewSignal(true),
		ACNoCache:         ui.NewSignal(false),
	}

	st.Manager = runner.NewManager(q, settings.MaxWorkers, func() {
		st.PostUI(func() {
			st.Bump()
		})
	})
	st.Manager.SetActiveChangeHook(func(running, completed, failed int) {
		st.PostUI(func() {
			st.handleActiveChange(running, completed, failed)
		})
	})
	st.RefreshDoctor()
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
		s.ToastMsg.Set(toast)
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
	s.ToastMsg.Set(s.T("已调用系统默认程序打开", "Opened with default app"))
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
	s.ToastMsg.Set(s.T("已在文件夹中定位输出文件", "Revealed output file in folder"))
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

// Bump triggers reactive re-render of queue/status views. Must be called on the UI thread.
func (s *AppState) Bump() {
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

// RefreshDoctor probes FFmpeg/ffprobe/auto-editor and updates DoctorSummary.
func (s *AppState) RefreshDoctor() {
	rep := ffmpeg.Doctor(context.Background(), s.FFmpegPath.Get(), s.FFprobePath.Get(), s.AutoEditorPath.Get())
	var parts []string
	if rep.FFmpeg.Found {
		parts = append(parts, "FFmpeg "+rep.FFmpeg.Version+" ("+rep.FFmpeg.Path+")")
	} else {
		parts = append(parts, "FFmpeg 未找到")
	}
	if len(rep.HWEncoders) > 0 {
		parts = append(parts, "硬件编码: "+strings.Join(rep.HWEncoders, ", "))
	}
	if rep.AutoEditor.Found {
		parts = append(parts, "Auto-Editor "+rep.AutoEditor.Version)
	}
	s.DoctorSummary.Set(strings.Join(parts, " · "))
}

// ApplyPreset loads a preset's TaskConfig into the active UI signals.
func (s *AppState) ApplyPreset(id string) {
	p, err := preset.Get(id)
	if err != nil {
		return
	}
	s.SelectedPreset.Set(id)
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
	if tc.OutputExtension != "" {
		s.OutputExtension.Set(tc.OutputExtension)
	}
	s.ToastMsg.Set(s.T("已应用预设: ", "Applied preset: ") + p.Name)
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
		Edit:         strings.TrimSpace(s.ACEditMethod.Get()),
		Threshold:    strings.TrimSpace(s.ACThreshold.Get()),
		Margin:       strings.TrimSpace(s.ACMargin.Get()),
		WhenSilent:   strings.TrimSpace(s.ACWhenSilent.Get()),
		WhenNormal:   strings.TrimSpace(s.ACWhenNormal.Get()),
		VideoCodec:   strings.TrimSpace(s.ACVideoCodec.Get()),
		AudioCodec:   strings.TrimSpace(s.ACAudioCodec.Get()),
		CRF:          strings.TrimSpace(s.ACCRF.Get()),
		FrameRate:    strings.TrimSpace(s.ACFrameRate.Get()),
		Resolution:   strings.TrimSpace(s.ACResolution.Get()),
		Faststart:    &fast,
		NoCache:      s.ACNoCache.Get(),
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
						s.Bump()
					})
				}
			}(t, f)
		}
	}
	if added > 0 {
		s.ToastMsg.Set(fmt.Sprintf(s.T("已导入 %d 个文件到队列", "Imported %d files into queue"), added))
	}
	s.Bump()
}

// EnqueueSpecialTask enqueues a Merge / AvsMix / CustomCommand / AutoCut task and switches to the queue page.
func (s *AppState) EnqueueSpecialTask(filePath string, cfg model.TaskConfig, taskType string, toast string) {
	s.Queue.AddTyped(filePath, cfg, taskType)
	s.ToastMsg.Set(toast)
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
		s.ToastMsg.Set("保存失败: " + err.Error())
		return err
	}
	s.RefreshDoctor()
	s.ToastMsg.Set(s.T("设置已保存到 settings.json", "Settings saved to settings.json"))
	return nil
}
