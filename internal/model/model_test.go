package model

import (
	"encoding/json"
	"testing"
)

func TestTaskStateTransitions(t *testing.T) {
	task := &Task{ID: "t1", State: StatePending}

	if _, err := task.Transition(StateCompleted); err == nil {
		t.Fatalf("expected pending -> completed to fail")
	}

	if prev, err := task.Transition(StateRunning); err != nil || prev != StatePending {
		t.Fatalf("expected pending -> running to succeed, got prev=%s err=%v", prev, err)
	}
	if task.StartedAt == "" {
		t.Fatalf("expected StartedAt to be populated on running")
	}

	if _, err := task.Transition(StatePaused); err != nil {
		t.Fatalf("expected running -> paused to succeed: %v", err)
	}
	if _, err := task.Transition(StateRunning); err != nil {
		t.Fatalf("expected paused -> running to succeed: %v", err)
	}
	if _, err := task.Transition(StateCompleted); err != nil {
		t.Fatalf("expected running -> completed to succeed: %v", err)
	}
	if task.CompletedAt == "" {
		t.Fatalf("expected CompletedAt to be populated on completed")
	}

	task.AppendLog("sample log")
	task.OutputPath = "/tmp/out.mp4"
	if err := task.Reset(); err != nil {
		t.Fatalf("expected Reset from completed to succeed: %v", err)
	}
	if task.State != StatePending || task.OutputPath != "" || len(task.LogLines) != 0 {
		t.Fatalf("expected Reset to clear state and runtime fields")
	}
}

func TestTaskConfigJSONRoundTrip(t *testing.T) {
	cfg := DefaultTaskConfig()
	cfg.Transcode.QualityMode = "crf"
	cfg.Transcode.QualityValue = 23
	cfg.Clip = &ClipConfig{
		ClipMode:          "extract",
		StartTime:         "00:00:05",
		EndTimeOrDuration: "00:00:20",
		UseCopyCodec:      true,
	}

	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded TaskConfig
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Transcode.VideoCodec != "libx264" || decoded.Transcode.QualityValue != 23 {
		t.Fatalf("unexpected decoded transcode: %+v", decoded.Transcode)
	}
	if decoded.Clip == nil || decoded.Clip.StartTime != "00:00:05" {
		t.Fatalf("unexpected decoded clip: %+v", decoded.Clip)
	}
}
