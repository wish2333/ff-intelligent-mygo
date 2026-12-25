package runner

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"ff-intelligent-mygo/internal/ffmpeg"
	"ff-intelligent-mygo/internal/model"
	"ff-intelligent-mygo/internal/proc"
)

// RunResult summarizes a single FFmpeg execution.
type RunResult struct {
	Command             string   `json:"command"`
	Args                []string `json:"args"`
	OutputPath          string   `json:"output_path"`
	OutputFileSizeBytes int64    `json:"output_file_size_bytes"`
	ElapsedMs           int64    `json:"elapsed_ms"`
	ExitCode            int      `json:"exit_code"`
	StderrTail          []string `json:"stderr_tail,omitempty"`
}

// ProgressCallback is invoked as FFmpeg reports stderr progress updates.
type ProgressCallback func(p model.TaskProgress, logLine string)

var (
	timeRe  = regexp.MustCompile(`time=(\d+):(\d+):(\d+(?:\.\d+)?)`)
	speedRe = regexp.MustCompile(`speed=\s*([^\s]+)`)
	fpsRe   = regexp.MustCompile(`fps=\s*([^\s]+)`)
	frameRe = regexp.MustCompile(`frame=\s*(\d+)`)
)

// ParseProgressLine extracts FFmpeg progress metrics from a single stderr line.
func ParseProgressLine(line string, totalSeconds float64) (model.TaskProgress, bool) {
	m := timeRe.FindStringSubmatch(line)
	if len(m) != 4 {
		return model.TaskProgress{}, false
	}
	h, _ := strconv.ParseFloat(m[1], 64)
	mi, _ := strconv.ParseFloat(m[2], 64)
	s, _ := strconv.ParseFloat(m[3], 64)
	cur := h*3600 + mi*60 + s

	var pct float64
	if totalSeconds > 0 {
		pct = (cur / totalSeconds) * 100
		if pct > 100 {
			pct = 100
		}
	}
	p := model.TaskProgress{
		Percent:        pct,
		CurrentSeconds: cur,
		TotalSeconds:   totalSeconds,
	}
	if sm := speedRe.FindStringSubmatch(line); len(sm) == 2 {
		p.Speed = sm[1]
		if totalSeconds > 0 && cur < totalSeconds {
			spdStr := strings.TrimSuffix(sm[1], "x")
			if spd, err := strconv.ParseFloat(spdStr, 64); err == nil && spd > 0.01 {
				remSec := (totalSeconds - cur) / spd
				p.EstimatedRemaining = formatETASeconds(remSec)
			}
		}
	}
	if fm := fpsRe.FindStringSubmatch(line); len(fm) == 2 {
		p.FPS = fm[1]
	}
	if frm := frameRe.FindStringSubmatch(line); len(frm) == 2 {
		p.Frame, _ = strconv.Atoi(frm[1])
	}
	return p, true
}

func formatETASeconds(sec float64) string {
	total := int(sec + 0.5)
	if total < 1 {
		return "<1s"
	}
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%dh%02dm%02ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm%02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// RunSingle executes one FFmpeg build result synchronously with context cancellation,
// automatic concat list file handling (for ts_concat/concat_protocol), and optional progress callback.
func RunSingle(ctx context.Context, build ffmpeg.BuildResult, totalSeconds float64, onProgress ProgressCallback) (RunResult, error) {
	args := append([]string(nil), build.Args...)

	// If this is a concat demuxer merge, materialize temp list.txt and clean it up afterwards.
	if len(build.ConcatFiles) > 0 {
		tmpFile, err := os.CreateTemp("", "ff-intelligent-concat-*.txt")
		if err != nil {
			return RunResult{}, fmt.Errorf("create concat list: %w", err)
		}
		tmpPath := tmpFile.Name()
		defer os.Remove(tmpPath)

		var sb strings.Builder
		for _, f := range build.ConcatFiles {
			escaped := strings.ReplaceAll(f, "'", `'\''`)
			fmt.Fprintf(&sb, "file '%s'\n", escaped)
		}
		if _, err := tmpFile.WriteString(sb.String()); err != nil {
			_ = tmpFile.Close()
			return RunResult{}, fmt.Errorf("write concat list: %w", err)
		}
		_ = tmpFile.Close()

		for i, a := range args {
			if a == "list.txt" {
				args[i] = tmpPath
				break
			}
		}
	}

	start := time.Now()
	cmd := exec.CommandContext(ctx, build.Binary, args...)
	proc.ConfigureCmd(cmd)

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return RunResult{}, err
	}
	if err := cmd.Start(); err != nil {
		return RunResult{}, fmt.Errorf("failed to start %s: %w", build.Binary, err)
	}

	var (
		tail   []string
		tailMu sync.Mutex
		doneCh = make(chan struct{})
	)
	go func() {
		defer close(doneCh)
		scanner := bufio.NewScanner(stderrPipe)
		scanner.Split(scanCRLF)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			tailMu.Lock()
			tail = append(tail, line)
			if len(tail) > 25 {
				tail = tail[len(tail)-25:]
			}
			tailMu.Unlock()
			if onProgress != nil {
				if p, ok := ParseProgressLine(line, totalSeconds); ok {
					onProgress(p, line)
				} else {
					onProgress(model.TaskProgress{}, line)
				}
			}
		}
	}()

	waitErr := cmd.Wait()
	<-doneCh

	res := RunResult{
		Command:    ffmpeg.FormatCommand(build.Binary, args),
		Args:       args,
		OutputPath: build.OutputPath,
		ElapsedMs:  time.Since(start).Milliseconds(),
		StderrTail: tail,
	}

	if waitErr != nil {
		if exitErr, ok := waitErr.(*exec.ExitError); ok {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.ExitCode = 1
		}
		return res, fmt.Errorf("ffmpeg exited with code %d: %w", res.ExitCode, waitErr)
	}

	if st, err := os.Stat(build.OutputPath); err == nil {
		res.OutputFileSizeBytes = st.Size()
	}
	return res, nil
}

// scanCRLF splits FFmpeg stderr on either \r or \n so live progress lines stream immediately.
func scanCRLF(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[0:i], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
