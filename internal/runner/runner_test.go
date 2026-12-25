package runner

import "testing"

func TestParseProgressLineComputesETA(t *testing.T) {
	line := "frame=  900 fps= 60 q=28.0 size=   10240kB time=00:00:30.00 bitrate=2796.2kbits/s speed=2.0x"
	p, ok := ParseProgressLine(line, 120.0)
	if !ok {
		t.Fatalf("expected progress line to parse")
	}
	if p.Percent != 25.0 {
		t.Fatalf("expected 25.0%%, got %.2f%%", p.Percent)
	}
	if p.EstimatedRemaining != "45s" {
		t.Fatalf("expected ETA 45s, got %q", p.EstimatedRemaining)
	}
}
