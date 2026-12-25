package ffmpeg

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"ff-intelligent-mygo/internal/proc"
)

// MediaInfo holds structured metadata extracted via ffprobe.
type MediaInfo struct {
	FilePath        string  `json:"file_path"`
	FormatName      string  `json:"format_name"`
	FormatLongName  string  `json:"format_long_name,omitempty"`
	Encoder         string  `json:"encoder,omitempty"`
	DurationSeconds float64 `json:"duration_seconds"`
	SizeBytes       int64   `json:"size_bytes"`
	BitRate         int64   `json:"bit_rate"`
	VideoCodec      string  `json:"video_codec,omitempty"`
	Width           int     `json:"width,omitempty"`
	Height          int     `json:"height,omitempty"`
	FPS             string  `json:"fps,omitempty"`
	AudioCodec      string  `json:"audio_codec,omitempty"`
	SampleRate      string  `json:"sample_rate,omitempty"`
	Channels        int     `json:"channels,omitempty"`
}

// StreamInfo holds detailed per-stream metadata for the Media Inspector UI.
type StreamInfo struct {
	Index         int    `json:"index"`
	CodecType     string `json:"codec_type"` // "video" | "audio" | "subtitle" | "data"
	CodecName     string `json:"codec_name"`
	CodecLongName string `json:"codec_long_name,omitempty"`
	CodecTag      string `json:"codec_tag,omitempty"`
	Profile       string `json:"profile,omitempty"`
	Width         int    `json:"width,omitempty"`
	Height        int    `json:"height,omitempty"`
	FPS           string `json:"fps,omitempty"`
	PixFmt        string `json:"pix_fmt,omitempty"`
	ColorSpace    string `json:"color_space,omitempty"`
	BitRate       int64  `json:"bit_rate,omitempty"`
	SampleRate    string `json:"sample_rate,omitempty"`
	Channels      int    `json:"channels,omitempty"`
	ChannelLayout string `json:"channel_layout,omitempty"`
	Language      string `json:"language,omitempty"`
	Title         string `json:"title,omitempty"`
}

// DetailedMediaInfo holds full ffprobe parsed format, streams, and pretty JSON.
type DetailedMediaInfo struct {
	Summary MediaInfo    `json:"summary"`
	Streams []StreamInfo `json:"streams"`
	RawJSON string       `json:"raw_json"`
}

// FormatFPS converts rational frame rates like "30000/1001" or "60/1" into readable values ("29.97", "60").
func FormatFPS(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0/0" {
		return ""
	}
	if numStr, denStr, ok := strings.Cut(raw, "/"); ok {
		num, err1 := strconv.ParseFloat(numStr, 64)
		den, err2 := strconv.ParseFloat(denStr, 64)
		if err1 == nil && err2 == nil && den > 0 && num > 0 {
			fps := num / den
			if math.Abs(fps-math.Round(fps)) < 0.01 {
				return fmt.Sprintf("%.0f", math.Round(fps))
			}
			return fmt.Sprintf("%.2f", fps)
		}
		return ""
	}
	return raw
}

type ffprobeOutput struct {
	Format struct {
		FormatName     string            `json:"format_name"`
		FormatLongName string            `json:"format_long_name"`
		Duration       string            `json:"duration"`
		Size           string            `json:"size"`
		BitRate        string            `json:"bit_rate"`
		Tags           map[string]string `json:"tags"`
	} `json:"format"`
	Streams []struct {
		Index          int               `json:"index"`
		CodecType      string            `json:"codec_type"`
		CodecName      string            `json:"codec_name"`
		CodecLongName  string            `json:"codec_long_name"`
		CodecTagString string            `json:"codec_tag_string"`
		Profile        string            `json:"profile"`
		Width          int               `json:"width"`
		Height         int               `json:"height"`
		AvgFrameRate   string            `json:"avg_frame_rate"`
		RFrameRate     string            `json:"r_frame_rate"`
		PixFmt         string            `json:"pix_fmt"`
		ColorSpace     string            `json:"color_space"`
		BitRate        string            `json:"bit_rate"`
		SampleRate     string            `json:"sample_rate"`
		Channels       int               `json:"channels"`
		ChannelLayout  string            `json:"channel_layout"`
		Tags           map[string]string `json:"tags"`
	} `json:"streams"`
}

// Probe inspects a media file using ffprobe JSON output.
func Probe(ctx context.Context, ffprobePath, filePath string) (MediaInfo, error) {
	det, err := ProbeDetailed(ctx, ffprobePath, filePath)
	if err != nil {
		return MediaInfo{}, err
	}
	return det.Summary, nil
}

// ProbeDetailed inspects a media file and returns format summary, all streams, and pretty JSON.
func ProbeDetailed(ctx context.Context, ffprobePath, filePath string) (DetailedMediaInfo, error) {
	if ffprobePath == "" {
		return DetailedMediaInfo{}, fmt.Errorf("ffprobe binary not found")
	}
	tctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		tctx,
		ffprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filePath,
	)
	proc.ConfigureCmd(cmd)
	out, err := cmd.Output()
	if err != nil {
		return DetailedMediaInfo{}, fmt.Errorf("ffprobe failed for %s: %w", filePath, err)
	}

	var parsed ffprobeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return DetailedMediaInfo{}, fmt.Errorf("parse ffprobe json: %w", err)
	}

	dur, _ := strconv.ParseFloat(parsed.Format.Duration, 64)
	size, _ := strconv.ParseInt(parsed.Format.Size, 10, 64)
	br, _ := strconv.ParseInt(parsed.Format.BitRate, 10, 64)

	info := MediaInfo{
		FilePath:        filePath,
		FormatName:      parsed.Format.FormatName,
		FormatLongName:  parsed.Format.FormatLongName,
		DurationSeconds: dur,
		SizeBytes:       size,
		BitRate:         br,
	}
	if parsed.Format.Tags != nil {
		info.Encoder = parsed.Format.Tags["encoder"]
		if info.Encoder == "" {
			info.Encoder = parsed.Format.Tags["ENCODER"]
		}
	}

	streams := make([]StreamInfo, 0, len(parsed.Streams))
	for _, st := range parsed.Streams {
		sbr, _ := strconv.ParseInt(st.BitRate, 10, 64)
		if sbr == 0 && st.Tags != nil {
			if bps := st.Tags["BPS"]; bps != "" {
				sbr, _ = strconv.ParseInt(bps, 10, 64)
			} else if bps := st.Tags["BPS-eng"]; bps != "" {
				sbr, _ = strconv.ParseInt(bps, 10, 64)
			}
		}
		fps := st.AvgFrameRate
		if fps == "" || fps == "0/0" {
			fps = st.RFrameRate
		}
		codecTag := strings.TrimSpace(st.CodecTagString)
		if strings.HasPrefix(codecTag, "[0]") {
			codecTag = ""
		}
		si := StreamInfo{
			Index:         st.Index,
			CodecType:     st.CodecType,
			CodecName:     st.CodecName,
			CodecLongName: st.CodecLongName,
			CodecTag:      codecTag,
			Profile:       st.Profile,
			Width:         st.Width,
			Height:        st.Height,
			FPS:           fps,
			PixFmt:        st.PixFmt,
			ColorSpace:    st.ColorSpace,
			BitRate:       sbr,
			SampleRate:    st.SampleRate,
			Channels:      st.Channels,
			ChannelLayout: st.ChannelLayout,
		}
		if st.Tags != nil {
			si.Language = st.Tags["language"]
			si.Title = st.Tags["title"]
		}
		streams = append(streams, si)

		switch st.CodecType {
		case "video":
			if info.VideoCodec == "" {
				info.VideoCodec = st.CodecName
				info.Width = st.Width
				info.Height = st.Height
				info.FPS = fps
			}
		case "audio":
			if info.AudioCodec == "" {
				info.AudioCodec = st.CodecName
				info.SampleRate = st.SampleRate
				info.Channels = st.Channels
			}
		}
	}

	var pretty bytes.Buffer
	rawJSON := string(out)
	if json.Indent(&pretty, out, "", "  ") == nil {
		rawJSON = pretty.String()
	}

	return DetailedMediaInfo{
		Summary: info,
		Streams: streams,
		RawJSON: rawJSON,
	}, nil
}
