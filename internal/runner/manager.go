package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"ff-intelligent-mygo/internal/autoeditor"
	"ff-intelligent-mygo/internal/config"
	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/proc"
	"ff-intelligent-mygo/internal/queue"
)

type activeProc struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
}

// Manager coordinates concurrent FFmpeg and auto-editor task execution with pause/resume/stop/retry/reset.
type Manager struct {
	q              *queue.Queue
	onChange       func()
	onProgress     func(taskID string, p model.TaskProgress)
	onLog          func(taskID string)
	onActiveChange func(running int, completed int, failed int)

	mu         sync.Mutex
	active     map[string]*activeProc
	sem        chan struct{}
	maxWorkers int
	inFlight   int
}

// NewManager creates a task execution manager backed by q.
func NewManager(q *queue.Queue, maxWorkers int, onChange func()) *Manager {
	if maxWorkers <= 0 {
		maxWorkers = 2
	}
	return &Manager{
		q:          q,
		onChange:   onChange,
		active:     make(map[string]*activeProc),
		sem:        make(chan struct{}, maxWorkers),
		maxWorkers: maxWorkers,
	}
}

// SetProgressHook registers a fine-grained callback fired on task progress ticks without triggering a full queue rebuild.
func (m *Manager) SetProgressHook(fn func(taskID string, p model.TaskProgress)) {
	m.mu.Lock()
	m.onProgress = fn
	m.mu.Unlock()
}

// SetLogHook registers a callback fired when a task appends a new log line.
func (m *Manager) SetLogHook(fn func(taskID string)) {
	m.mu.Lock()
	m.onLog = fn
	m.mu.Unlock()
}

// SetActiveChangeHook registers a callback fired whenever the number of running tasks changes.
func (m *Manager) SetActiveChangeHook(fn func(running int, completed int, failed int)) {
	m.mu.Lock()
	m.onActiveChange = fn
	m.mu.Unlock()
}

func (m *Manager) notify() {
	if m.onChange != nil {
		m.onChange()
	}
}

func (m *Manager) notifyProgress(taskID string, p model.TaskProgress) {
	m.mu.Lock()
	hook := m.onProgress
	m.mu.Unlock()
	if hook != nil {
		hook(taskID, p)
		return
	}
	m.notify()
}

func (m *Manager) notifyLog(taskID string) {
	m.mu.Lock()
	hook := m.onLog
	m.mu.Unlock()
	if hook != nil {
		hook(taskID)
		return
	}
	m.notify()
}

func (m *Manager) notifyActive(delta int) {
	m.mu.Lock()
	m.inFlight += delta
	if m.inFlight < 0 {
		m.inFlight = 0
	}
	running := m.inFlight
	hook := m.onActiveChange
	m.mu.Unlock()
	if hook != nil {
		sum := m.q.Summary()
		hook(running, sum.Completed, sum.Failed)
	}
}

// hasDedicatedConfig reports whether a task was enqueued with a specialized workflow config
// (Merge, AvsMix, CustomCommand, or AutoEditor) that should not be overwritten by the generic Transcode form.
func hasDedicatedConfig(t *model.Task) bool {
	return t.TaskType == "auto_editor" ||
		t.Config.Merge != nil ||
		t.Config.AvsMix != nil ||
		t.Config.CustomCommand != nil ||
		len(t.Config.AutoEditorParams) > 0
}

// StartTask starts a single pending task in a background goroutine.
func (m *Manager) StartTask(taskID string, cfg model.TaskConfig) error {
	task, ok := m.q.Get(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	if !task.HasCustomConfig && !hasDedicatedConfig(task) {
		var savedClip *model.ClipConfig
		if task.HasCustomClip && task.Config.Clip != nil {
			c := *task.Config.Clip
			savedClip = &c
		}
		task.Config = cfg
		if savedClip != nil {
			task.Config.Clip = savedClip
		}
	}
	if _, err := task.Transition(model.StateRunning); err != nil {
		return err
	}
	m.notify()
	m.notifyActive(1)

	go m.executeTask(task)
	return nil
}

// StartAllPending starts all pending tasks in the queue.
func (m *Manager) StartAllPending(cfg model.TaskConfig) int {
	started := 0
	for _, t := range m.q.List() {
		if t.State == model.StatePending {
			if err := m.StartTask(t.ID, cfg); err == nil {
				started++
			}
		}
	}
	return started
}

// PauseTask suspends a running task via OS-level process suspend.
func (m *Manager) PauseTask(taskID string) error {
	task, ok := m.q.Get(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	m.mu.Lock()
	ap := m.active[taskID]
	m.mu.Unlock()
	if ap == nil || ap.cmd == nil || ap.cmd.Process == nil {
		return fmt.Errorf("task %s has no active process", taskID)
	}
	if err := proc.Suspend(ap.cmd.Process.Pid); err != nil {
		return err
	}
	if _, err := task.Transition(model.StatePaused); err != nil {
		return err
	}
	m.notify()
	return nil
}

// ResumeTask resumes a paused task via OS-level process resume.
func (m *Manager) ResumeTask(taskID string) error {
	task, ok := m.q.Get(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	m.mu.Lock()
	ap := m.active[taskID]
	m.mu.Unlock()
	if ap == nil || ap.cmd == nil || ap.cmd.Process == nil {
		return fmt.Errorf("task %s has no active process", taskID)
	}
	if err := proc.Resume(ap.cmd.Process.Pid); err != nil {
		return err
	}
	if _, err := task.Transition(model.StateRunning); err != nil {
		return err
	}
	m.notify()
	return nil
}

// StopTask cancels a pending, running, or paused task and kills its process tree.
func (m *Manager) StopTask(taskID string) error {
	task, ok := m.q.Get(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	m.mu.Lock()
	ap := m.active[taskID]
	m.mu.Unlock()

	if ap != nil {
		if ap.cmd != nil && ap.cmd.Process != nil {
			_ = proc.Resume(ap.cmd.Process.Pid) // ensure paused process can exit
			_ = proc.KillTree(ap.cmd.Process.Pid)
		}
		ap.cancel()
	}
	if task.CanTransition(model.StateCancelled) {
		_, _ = task.Transition(model.StateCancelled)
	}
	m.notify()
	return nil
}

// StopAll stops all running and paused tasks.
func (m *Manager) StopAll() {
	for _, t := range m.q.List() {
		if t.State == model.StateRunning || t.State == model.StatePaused {
			_ = m.StopTask(t.ID)
		}
	}
}

// RetryTask moves a failed task back to pending (preserving logs per StateMachine.md).
func (m *Manager) RetryTask(taskID string) error {
	task, ok := m.q.Get(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	if _, err := task.Transition(model.StatePending); err != nil {
		return err
	}
	task.Error = ""
	m.notify()
	return nil
}

// ResetTask clears runtime fields and moves completed/cancelled back to pending.
func (m *Manager) ResetTask(taskID string) error {
	task, ok := m.q.Get(taskID)
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}
	if err := task.Reset(); err != nil {
		return err
	}
	m.notify()
	return nil
}

// ClearCompleted removes all completed and cancelled tasks from the queue.
func (m *Manager) ClearCompleted() int {
	removed := 0
	for _, t := range m.q.List() {
		if t.State == model.StateCompleted || t.State == model.StateCancelled {
			if err := m.q.Remove(t.ID); err == nil {
				removed++
			}
		}
	}
	if removed > 0 {
		m.notify()
	}
	return removed
}

func (m *Manager) executeTask(task *model.Task) {
	defer m.notifyActive(-1)

	m.sem <- struct{}{}
	defer func() { <-m.sem }()

	// If cancelled while waiting for semaphore, exit immediately.
	if task.State == model.StateCancelled {
		m.notify()
		return
	}

	if task.TaskType == "auto_editor" {
		m.executeAutoEditorTask(task)
		return
	}
	m.executeFFmpegTask(task)
}

func (m *Manager) executeAutoEditorTask(task *model.Task) {
	settings, _ := config.Load()
	aeBin, _ := ffmpeg.ResolveBinary("auto-editor", settings.AutoEditorPath)
	if aeBin == "" {
		task.Error = "auto-editor binary not found"
		task.AppendLog("[ERROR] auto-editor binary not found")
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}

	var params autoeditor.Params
	if len(task.Config.AutoEditorParams) > 0 {
		if raw, err := json.Marshal(task.Config.AutoEditorParams); err == nil {
			_ = json.Unmarshal(raw, &params)
		}
	}

	absInput, err := autoeditor.ValidateLocalInput(task.FilePath)
	if err != nil {
		task.Error = err.Error()
		task.AppendLog("[ERROR] " + err.Error())
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}

	outDir := task.Config.OutputDir
	if outDir == "" {
		outDir = settings.DefaultOutputDir
	}
	if outDir == "" {
		outDir = filepath.Dir(absInput)
	}
	ext := task.Config.Transcode.OutputExtension
	if ext == "" {
		ext = filepath.Ext(absInput)
	}
	outPath, err := autoeditor.GenerateOutputPath(absInput, outDir, task.ID, ext)
	if err != nil {
		task.Error = err.Error()
		task.AppendLog("[ERROR] " + err.Error())
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}
	task.OutputPath = outPath

	argv := autoeditor.BuildCommand(absInput, params, aeBin, outPath)
	task.AppendLog("$ " + strings.Join(argv, " "))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	proc.ConfigureCmd(cmd)
	cmd.Env = append(os.Environ(), "NO_COLOR=1")

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		task.Error = err.Error()
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		task.Error = err.Error()
		task.AppendLog("[ERROR] " + err.Error())
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}

	m.mu.Lock()
	m.active[task.ID] = &activeProc{cmd: cmd, cancel: cancel}
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.active, task.ID)
		m.mu.Unlock()
	}()

	doneRead := make(chan struct{})
	go func() {
		defer close(doneRead)
		sc := bufio.NewScanner(stdoutPipe)
		sc.Split(scanCRLF)
		for sc.Scan() {
			seg := autoeditor.ParseSegment(sc.Text())
			if seg == nil {
				continue
			}
			if seg.Type == "progress" {
				p := model.TaskProgress{
					Percent:            seg.Progress,
					CurrentSeconds:     seg.Current,
					TotalSeconds:       seg.Total,
					EstimatedRemaining: fmt.Sprintf("%.0fs", seg.ETASeconds),
				}
				task.SetProgress(p)
				m.notifyProgress(task.ID, p)
			} else if seg.Message != "" {
				task.AppendLog(seg.Message)
				m.notifyLog(task.ID)
			}
		}
	}()

	waitErr := cmd.Wait()
	<-doneRead
	if s := strings.TrimSpace(stderrBuf.String()); s != "" {
		task.AppendLog(s)
	}

	if task.State == model.StateCancelled {
		m.notify()
		return
	}
	if waitErr != nil {
		task.Error = waitErr.Error()
		_, _ = task.Transition(model.StateFailed)
	} else {
		if st, err := os.Stat(task.OutputPath); err == nil {
			task.OutputFileSizeBytes = st.Size()
		}
		task.SetProgress(model.TaskProgress{Percent: 100})
		_, _ = task.Transition(model.StateCompleted)
	}
	m.notify()
}

func (m *Manager) executeFFmpegTask(task *model.Task) {
	settings, _ := config.Load()
	ffBin, _ := ffmpeg.ResolveBinary("ffmpeg", settings.FFmpegPath)
	if ffBin == "" {
		task.Error = "FFmpeg binary not found"
		task.AppendLog("[ERROR] FFmpeg binary not found")
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}

	totalSec := task.DurationSeconds
	if totalSec <= 0 {
		if fpBin, _ := ffmpeg.ResolveBinary("ffprobe", settings.FFprobePath); fpBin != "" {
			if info, err := ffmpeg.Probe(context.Background(), fpBin, task.FilePath); err == nil {
				totalSec = info.DurationSeconds
				task.DurationSeconds = totalSec
			}
		}
	}

	cfg := task.Config
	if cfg.OutputDir == "" {
		cfg.OutputDir = settings.DefaultOutputDir
	}
	buildRes, err := ffmpeg.BuildCommandWithDuration(ffBin, task.FilePath, "", cfg, totalSec, false)
	if err != nil {
		task.Error = err.Error()
		task.AppendLog("[ERROR] " + err.Error())
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}
	task.OutputPath = buildRes.OutputPath
	task.AppendLog("$ " + buildRes.Command)

	args := append([]string(nil), buildRes.Args...)
	if len(buildRes.ConcatFiles) > 0 {
		tmpFile, err := os.CreateTemp("", "ff-intelligent-concat-*.txt")
		if err != nil {
			task.Error = err.Error()
			_, _ = task.Transition(model.StateFailed)
			m.notify()
			return
		}
		tmpPath := tmpFile.Name()
		defer os.Remove(tmpPath)
		for _, f := range buildRes.ConcatFiles {
			esc := strings.ReplaceAll(f, "'", `'\''`)
			fmt.Fprintf(tmpFile, "file '%s'\n", esc)
		}
		_ = tmpFile.Close()
		for i, a := range args {
			if a == "list.txt" {
				args[i] = tmpPath
				break
			}
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cmd := exec.CommandContext(ctx, buildRes.Binary, args...)
	proc.ConfigureCmd(cmd)
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		task.Error = err.Error()
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}
	if err := cmd.Start(); err != nil {
		task.Error = err.Error()
		task.AppendLog("[ERROR] " + err.Error())
		_, _ = task.Transition(model.StateFailed)
		m.notify()
		return
	}

	m.mu.Lock()
	m.active[task.ID] = &activeProc{cmd: cmd, cancel: cancel}
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.active, task.ID)
		m.mu.Unlock()
	}()

	doneRead := make(chan struct{})
	go func() {
		defer close(doneRead)
		sc := bufio.NewScanner(stderrPipe)
		sc.Split(scanCRLF)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			task.AppendLog(line)
			if p, ok := ParseProgressLine(line, totalSec); ok {
				task.SetProgress(p)
				m.notifyProgress(task.ID, p)
			} else {
				m.notifyLog(task.ID)
			}
		}
	}()

	waitErr := cmd.Wait()
	<-doneRead

	if task.State == model.StateCancelled {
		m.notify()
		return
	}
	if waitErr != nil {
		task.Error = waitErr.Error()
		_, _ = task.Transition(model.StateFailed)
	} else {
		if st, err := os.Stat(task.OutputPath); err == nil {
			task.OutputFileSizeBytes = st.Size()
		}
		task.SetProgress(model.TaskProgress{Percent: 100, CurrentSeconds: totalSec, TotalSeconds: totalSec})
		_, _ = task.Transition(model.StateCompleted)
	}
	m.notify()
}
