package ffmpeg

import (
	"strconv"
	"strings"
)

// VideoCodecSpec describes parameter compatibility rules for a video encoder.
type VideoCodecSpec struct {
	SupportedQualityModes []string
	DefaultQualityMode    string
	DefaultQualityValue   string
	PresetKind            string // "x264" | "nvenc" | "svtav1" | "none"
	DefaultPreset         string
}

var videoCodecSpecs = map[string]VideoCodecSpec{
	// Reference baseline: docs/references/encoding-recommendations.md
	"libx264": {
		SupportedQualityModes: []string{"crf", "qp"},
		DefaultQualityMode:    "crf",
		DefaultQualityValue:   "23",
		PresetKind:            "x264",
		DefaultPreset:         "medium",
	},
	"libx265": {
		SupportedQualityModes: []string{"crf", "qp"},
		DefaultQualityMode:    "crf",
		DefaultQualityValue:   "24",
		PresetKind:            "x264",
		DefaultPreset:         "medium",
	},
	"libsvtav1": {
		SupportedQualityModes: []string{"crf"},
		DefaultQualityMode:    "crf",
		DefaultQualityValue:   "32",
		PresetKind:            "svtav1",
		DefaultPreset:         "6",
	},
	"libvpx-vp9": {
		SupportedQualityModes: []string{"crf"},
		DefaultQualityMode:    "crf",
		DefaultQualityValue:   "31",
		PresetKind:            "none",
		DefaultPreset:         "",
	},
	"h264_nvenc": {
		SupportedQualityModes: []string{"cq", "qp"},
		DefaultQualityMode:    "cq",
		DefaultQualityValue:   "28",
		PresetKind:            "nvenc",
		DefaultPreset:         "p6",
	},
	"hevc_nvenc": {
		SupportedQualityModes: []string{"cq", "qp"},
		DefaultQualityMode:    "cq",
		DefaultQualityValue:   "28",
		PresetKind:            "nvenc",
		DefaultPreset:         "p6",
	},
	"av1_nvenc": {
		SupportedQualityModes: []string{"cq", "qp"},
		DefaultQualityMode:    "cq",
		DefaultQualityValue:   "36",
		PresetKind:            "nvenc",
		DefaultPreset:         "p6",
	},
	"h264_videotoolbox": {
		SupportedQualityModes: []string{"q"},
		DefaultQualityMode:    "q",
		DefaultQualityValue:   "65",
		PresetKind:            "none",
		DefaultPreset:         "",
	},
	"hevc_videotoolbox": {
		SupportedQualityModes: []string{"q"},
		DefaultQualityMode:    "q",
		DefaultQualityValue:   "65",
		PresetKind:            "none",
		DefaultPreset:         "",
	},
	"h264_qsv": {
		SupportedQualityModes: []string{"qp"},
		DefaultQualityMode:    "qp",
		DefaultQualityValue:   "28",
		PresetKind:            "x264",
		DefaultPreset:         "medium",
	},
	"hevc_qsv": {
		SupportedQualityModes: []string{"qp"},
		DefaultQualityMode:    "qp",
		DefaultQualityValue:   "30",
		PresetKind:            "x264",
		DefaultPreset:         "medium",
	},
	"av1_qsv": {
		SupportedQualityModes: []string{"qp"},
		DefaultQualityMode:    "qp",
		DefaultQualityValue:   "32",
		PresetKind:            "x264",
		DefaultPreset:         "medium",
	},
	"h264_amf": {
		SupportedQualityModes: []string{"qp"},
		DefaultQualityMode:    "qp",
		DefaultQualityValue:   "34",
		PresetKind:            "none",
		DefaultPreset:         "",
	},
	"hevc_amf": {
		SupportedQualityModes: []string{"qp"},
		DefaultQualityMode:    "qp",
		DefaultQualityValue:   "32",
		PresetKind:            "none",
		DefaultPreset:         "",
	},
}

// GetVideoCodecSpec returns compatibility metadata for a known video codec.
func GetVideoCodecSpec(codec string) (VideoCodecSpec, bool) {
	spec, ok := videoCodecSpecs[strings.ToLower(strings.TrimSpace(codec))]
	return spec, ok
}

// IsLosslessAudioCodec reports whether an audio codec is lossless (does not take -b:a).
func IsLosslessAudioCodec(codec string) bool {
	c := strings.ToLower(strings.TrimSpace(codec))
	return c == "flac" || c == "alac" || c == "wav" || strings.HasPrefix(c, "pcm_")
}

// IsAudioOnlyExtension reports whether an output extension is audio-only.
func IsAudioOnlyExtension(ext string) bool {
	e := strings.ToLower(strings.TrimSpace(ext))
	switch e {
	case ".mp3", ".m4a", ".flac", ".wav", ".opus", ".aac", ".ogg":
		return true
	}
	return false
}

// IsValidNVENCLevel reports whether p is a valid NVENC preset (p1-p7 or legacy fast/medium/slow).
func IsValidNVENCPreset(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "p1", "p2", "p3", "p4", "p5", "p6", "p7", "fast", "medium", "slow", "default", "hq", "hp", "bd", "ll", "llhq", "llhp":
		return true
	}
	return false
}

// IsValidSVTAV1Preset reports whether p is a valid SVT-AV1 numeric preset (0-13).
func IsValidSVTAV1Preset(p string) bool {
	n, err := strconv.Atoi(strings.TrimSpace(p))
	return err == nil && n >= 0 && n <= 13
}

func supportsQualityMode(spec VideoCodecSpec, mode string) bool {
	for _, m := range spec.SupportedQualityModes {
		if m == mode {
			return true
		}
	}
	return false
}
