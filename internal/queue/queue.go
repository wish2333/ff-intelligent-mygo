package queue

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"ff-intelligent-mygo/internal/config"
	"ff-intelligent-mygo/internal/model"
)

// Summary aggregates task counts by state.
type Summary struct {
	Total     int `json:"total"`
	Pending   int `json:"pending"`
	Running   int `json:"running"`
	Paused    int `json:"paused"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Cancelled int `json:"cancelled"`
}

// Queue manages tasks with thread-safe access and optional JSON persistence.
type Queue struct {
	mu       sync.RWMutex
	tasks    []*model.Task
	savePath string
}

// New creates an in-memory Queue backed by queue.json in AppDataDir when available.
func New() *Queue {
	q := &Queue{}
	if dir, err := config.AppDataDir(); err == nil {
		q.savePath = filepath.Join(dir, "queue.json")
	}
	return q
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Add appends a new pending ffmpeg task for filePath and persists the queue.
func (q *Queue) Add(filePath string, cfg model.TaskConfig) *model.Task {
	return q.AddTyped(filePath, cfg, "ffmpeg")
}

// AddTyped appends a new pending task with an explicit taskType ("ffmpeg" or "auto_editor").
func (q *Queue) AddTyped(filePath string, cfg model.TaskConfig, taskType string) *model.Task {
	q.mu.Lock()
	defer q.mu.Unlock()

	if taskType == "" {
		taskType = "ffmpeg"
	}
	var size int64
	if st, err := os.Stat(filePath); err == nil {
		size = st.Size()
	}
	t := &model.Task{
		ID:            newID(),
		FilePath:      filePath,
		FileName:      filepath.Base(filePath),
		FileSizeBytes: size,
		Config:        cfg,
		TaskType:      taskType,
		State:         model.StatePending,
		CreatedAt:     time.Now().Format(time.RFC3339),
	}
	q.tasks = append(q.tasks, t)
	_ = q.saveLocked()
	return t
}

// List returns a shallow slice copy of current tasks.
func (q *Queue) List() []*model.Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := make([]*model.Task, len(q.tasks))
	copy(out, q.tasks)
	return out
}

// Get finds a task by ID.
func (q *Queue) Get(id string) (*model.Task, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	for _, t := range q.tasks {
		if t.ID == id {
			return t, true
		}
	}
	return nil, false
}

// Remove deletes a task by ID.
func (q *Queue) Remove(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, t := range q.tasks {
		if t.ID == id {
			q.tasks = append(q.tasks[:i], q.tasks[i+1:]...)
			return q.saveLocked()
		}
	}
	return fmt.Errorf("task not found: %s", id)
}

// MoveTask shifts a task up (delta < 0) or down (delta > 0) in the queue and persists.
func (q *Queue) MoveTask(id string, delta int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, t := range q.tasks {
		if t.ID == id {
			target := i + delta
			if target < 0 || target >= len(q.tasks) {
				return false
			}
			q.tasks[i], q.tasks[target] = q.tasks[target], q.tasks[i]
			_ = q.saveLocked()
			return true
		}
	}
	return false
}

// ReorderByIDs applies a new ordering for the subset of tasks listed in orderedIDs
// while keeping any filtered-out tasks pinned at their original positions.
func (q *Queue) ReorderByIDs(orderedIDs []string) bool {
	if len(orderedIDs) <= 1 {
		return false
	}
	q.mu.Lock()
	defer q.mu.Unlock()

	byID := make(map[string]*model.Task, len(q.tasks))
	for _, t := range q.tasks {
		byID[t.ID] = t
	}
	inSubset := make(map[string]bool, len(orderedIDs))
	reordered := make([]*model.Task, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		if t, ok := byID[id]; ok && !inSubset[id] {
			inSubset[id] = true
			reordered = append(reordered, t)
		}
	}
	if len(reordered) <= 1 {
		return false
	}

	changed := false
	idx := 0
	for i, t := range q.tasks {
		if inSubset[t.ID] {
			if q.tasks[i] != reordered[idx] {
				changed = true
			}
			q.tasks[i] = reordered[idx]
			idx++
		}
	}
	if changed {
		_ = q.saveLocked()
	}
	return changed
}

// Summary returns counts by state.
func (q *Queue) Summary() Summary {
	q.mu.RLock()
	defer q.mu.RUnlock()
	var s Summary
	s.Total = len(q.tasks)
	for _, t := range q.tasks {
		switch t.State {
		case model.StatePending:
			s.Pending++
		case model.StateRunning:
			s.Running++
		case model.StatePaused:
			s.Paused++
		case model.StateCompleted:
			s.Completed++
		case model.StateFailed:
			s.Failed++
		case model.StateCancelled:
			s.Cancelled++
		}
	}
	return s
}

// Load restores tasks from disk, resetting interrupted running/paused tasks to pending.
func (q *Queue) Load() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.savePath == "" {
		return nil
	}
	raw, err := os.ReadFile(q.savePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var loaded []*model.Task
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return err
	}
	for _, t := range loaded {
		if t.State == model.StateRunning || t.State == model.StatePaused {
			t.State = model.StatePending
		}
	}
	q.tasks = loaded
	return nil
}

func (q *Queue) saveLocked() error {
	if q.savePath == "" {
		return nil
	}
	raw, err := json.MarshalIndent(q.tasks, "", "  ")
	if err != nil {
		return err
	}
	tmp := q.savePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, q.savePath)
}
