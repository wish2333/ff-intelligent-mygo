package ffmpeg

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"ff-intelligent-mygo/internal/proc"
)

// BinaryStatus describes a discovered external executable.
type BinaryStatus struct {
	Name      string `json:"name"`
	Found     bool   `json:"found"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	Source    string `json:"source,omitempty"`
	ErrorHint string `json:"error_hint,omitempty"`
}

// DoctorReport summarizes environment readiness for FFmpeg, ffprobe, auto-editor, and HW encoders.
type DoctorReport struct {
	OS           string       `json:"os"`
	Arch         string       `json:"arch"`
	FFmpeg       BinaryStatus `json:"ffmpeg"`
	FFprobe      BinaryStatus `json:"ffprobe"`
	AutoEditor   BinaryStatus `json:"auto_editor"`
	HWEncoders   []string     `json:"hw_encoders"`
	Ready        bool         `json:"ready"`
}

var versionRe = regexp.MustCompile(`(?i)(?:ffmpeg|ffprobe)\s+version\s+([^\s]+)`)

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// ResolveBinary locates an executable following priority:
// 1. explicit override path
// 2. sibling ./ffmpeg/ folder next to current executable
// 3. platform-known install paths
// 4. system PATH
func ResolveBinary(name, override string) (string, string) {
	bin := exeName(name)

	if override = strings.TrimSpace(override); override != "" {
		candidate := override
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			candidate = filepath.Join(candidate, bin)
		}
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate, "user"
		}
	}

	if self, err := os.Executable(); err == nil {
		localDir := filepath.Join(filepath.Dir(self), "ffmpeg", bin)
		if st, err := os.Stat(localDir); err == nil && !st.IsDir() {
			return localDir, "local"
		}
	}

	var known []string
	switch runtime.GOOS {
	case "darwin":
		if runtime.GOARCH == "arm64" {
			known = []string{filepath.Join("/opt/homebrew/bin", bin), filepath.Join("/usr/local/bin", bin)}
		} else {
			known = []string{filepath.Join("/usr/local/bin", bin), filepath.Join("/opt/homebrew/bin", bin)}
		}
	case "linux":
		known = []string{
			filepath.Join("/usr/bin", bin),
			filepath.Join("/usr/local/bin", bin),
			filepath.Join("/snap/bin", bin),
		}
	}
	for _, p := range known {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, "system"
		}
	}

	if found, err := exec.LookPath(name); err == nil {
		return found, "path"
	}
	return "", ""
}

// InspectBinary resolves a binary and queries its version string.
func InspectBinary(ctx context.Context, name, override string) BinaryStatus {
	p, src := ResolveBinary(name, override)
	if p == "" {
		return BinaryStatus{
			Name:      name,
			Found:     false,
			ErrorHint: "Install " + name + " or configure its path in settings.json / CLI flags.",
		}
	}

	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	flag := "-version"
	if name == "auto-editor" {
		flag = "--version"
	}
	cmd := exec.CommandContext(tctx, p, flag)
	proc.ConfigureCmd(cmd)
	out, err := cmd.CombinedOutput()
	ver := ""
	if err == nil {
		text := strings.TrimSpace(string(out))
		if m := versionRe.FindStringSubmatch(text); len(m) == 2 {
			ver = m[1]
		} else if lines := strings.Split(text, "\n"); len(lines) > 0 {
			ver = strings.TrimSpace(lines[0])
		}
	}
	return BinaryStatus{
		Name:    name,
		Found:   true,
		Path:    p,
		Version: ver,
		Source:  src,
	}
}

// DetectHWEncoders inspects `ffmpeg -encoders` for common hardware encoders.
func DetectHWEncoders(ctx context.Context, ffmpegPath string) []string {
	if ffmpegPath == "" {
		return nil
	}
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(tctx, ffmpegPath, "-hide_banner", "-encoders")
	proc.ConfigureCmd(cmd)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	text := string(out)
	candidates := []string{
		"h264_videotoolbox", "hevc_videotoolbox",
		"h264_nvenc", "hevc_nvenc", "av1_nvenc",
		"h264_amf", "hevc_amf", "av1_amf",
		"h264_qsv", "hevc_qsv", "av1_qsv",
	}
	var found []string
	for _, c := range candidates {
		if strings.Contains(text, " "+c+" ") || strings.Contains(text, "\t"+c+" ") {
			found = append(found, c)
		}
	}
	return found
}

// Doctor runs a full environment diagnostic.
func Doctor(ctx context.Context, ffmpegOverride, ffprobeOverride, autoEditorOverride string) DoctorReport {
	ff := InspectBinary(ctx, "ffmpeg", ffmpegOverride)
	if ffprobeOverride == "" && ff.Found {
		sibling := filepath.Join(filepath.Dir(ff.Path), exeName("ffprobe"))
		if st, err := os.Stat(sibling); err == nil && !st.IsDir() {
			ffprobeOverride = sibling
		}
	}
	fp := InspectBinary(ctx, "ffprobe", ffprobeOverride)
	ae := InspectBinary(ctx, "auto-editor", autoEditorOverride)
	hw := DetectHWEncoders(ctx, ff.Path)

	return DoctorReport{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		FFmpeg:     ff,
		FFprobe:    fp,
		AutoEditor: ae,
		HWEncoders: hw,
		Ready:      ff.Found && fp.Found,
	}
}
