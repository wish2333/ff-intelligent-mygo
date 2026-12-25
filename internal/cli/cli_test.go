package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestGuideJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"guide", "--json"}, &out, &errBuf)
	if code != ExitOK {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errBuf.String())
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.OK || env.Command != "guide" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
}

func TestBuildJSONAndInvalidArgs(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"build", "--json"}, &out, &errBuf)
	if code != ExitInvalidArg {
		t.Fatalf("expected exit %d for missing -i, got %d", ExitInvalidArg, code)
	}

	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{"build", "-i", "/tmp/a.mov", "--preset", "builtin-h264-balanced", "--json"}, &out, &errBuf)
	if code != ExitOK {
		t.Fatalf("expected exit 0, got %d (stdout=%s stderr=%s)", code, out.String(), errBuf.String())
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.OK {
		t.Fatalf("expected ok=true, got %+v", env)
	}
}

func TestMergeAvsMixAndAutoCutDryRun(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "merge filter_complex",
			args: []string{"merge", "--files", "a.mp4,b.mp4", "--mode", "filter_complex", "-o", "out.mp4", "--dry-run", "--json"},
			want: "concat=n=2:v=1:a=1",
		},
		{
			name: "avsmix burn subtitle",
			args: []string{"avsmix", "-i", "v.mp4", "--subtitle", "zh.srt", "--sub-mode", "burn", "-o", "out.mp4", "--dry-run", "--json"},
			want: "subtitles=",
		},
		{
			name: "auto-cut preview",
			args: []string{"auto-cut", "-i", "talk.mp4", "--edit", "audio", "--threshold", "0.04", "--margin", "0.3s", "--dry-run", "--json"},
			want: "--edit audio:0.04",
		},
	}

	for _, tc := range cases {
		var out, errBuf bytes.Buffer
		code := Run(context.Background(), tc.args, &out, &errBuf)
		if code != ExitOK {
			t.Fatalf("%s failed with code %d (stdout=%s stderr=%s)", tc.name, code, out.String(), errBuf.String())
		}
		if !strings.Contains(out.String(), tc.want) {
			t.Fatalf("%s expected %q in %s", tc.name, tc.want, out.String())
		}
	}
}
