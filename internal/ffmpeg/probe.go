package ffmpeg

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"time"

	"ff-intelligent-mygo/internal/proc"
)

// MediaInfo holds structured metadata extracted via ffprobe.
type MediaInfo struct {
	FilePath        string  `json:"file_path"`
	FormatName      string  `json:"format_name"`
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

type ffprobeOutput struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
		Size       string `json:"size"`
		BitRate    string `json:"bit_rate"`
	} `json:"format"`
	Streams []struct {
		Index         int               `json:"index"`
		CodecType     string            `json:"codec_type"`
		CodecName     string            `json:"codec_name"`
		CodecLongName string            `json:"codec_long_name"`
		Profile       string            `json:"profile"`
		Width         int               `json:"width"`
		Height        int               `json:"height"`
		AvgFrameRate  string            `json:"avg_frame_rate"`
		PixFmt        string            `json:"pix_fmt"`
		ColorSpace    string            `json:"color_space"`
		BitRate       string            `json:"bit_rate"`
		SampleRate    string            `json:"sample_rate"`
		Channels      int               `json:"channels"`
		ChannelLayout string            `json:"channel_layout"`
		Tags          map[string]string `json:"tags"`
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
		DurationSeconds: dur,
		SizeBytes:       size,
		BitRate:         br,
	}

	streams := make([]StreamInfo, 0, len(parsed.Streams))
	for _, st := range parsed.Streams {
		sbr, _ := strconv.ParseInt(st.BitRate, 10, 64)
		si := StreamInfo{
			Index:         st.Index,
			CodecType:     st.CodecType,
			CodecName:     st.CodecName,
			CodecLongName: st.CodecLongName,
			Profile:       st.Profile,
			Width:         st.Width,
			Height:        st.Height,
			FPS:           st.AvgFrameRate,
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
				info.FPS = st.AvgFrameRate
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
