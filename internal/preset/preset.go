package preset

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"ff-intelligent-mygo/internal/config"
	"ff-intelligent-mygo/internal/model"
)

// Builtins returns curated built-in presets available to both CLI and GUI.
func Builtins() []model.Preset {
	h264 := model.DefaultTaskConfig()
	h264.Transcode.VideoCodec = "libx264"
	h264.Transcode.QualityMode = "crf"
	h264.Transcode.QualityValue = 23
	h264.Transcode.Preset = "medium"
	h264.Transcode.PixelFormat = "yuv420p"
	h264.Transcode.AudioCodec = "aac"
	h264.Transcode.AudioBitrate = "192k"

	hevc := model.DefaultTaskConfig()
	hevc.Transcode.VideoCodec = "libx265"
	hevc.Transcode.QualityMode = "crf"
	hevc.Transcode.QualityValue = 26
	hevc.Transcode.Preset = "medium"
	hevc.Transcode.AudioCodec = "aac"
	hevc.Transcode.AudioBitrate = "160k"

	remux := model.DefaultTaskConfig()
	remux.Transcode.VideoCodec = "copy"
	remux.Transcode.AudioCodec = "copy"
	remux.Transcode.OutputExtension = ".mp4"

	social := model.DefaultTaskConfig()
	social.Transcode.VideoCodec = "libx264"
	social.Transcode.QualityMode = "crf"
	social.Transcode.QualityValue = 28
	social.Transcode.Preset = "medium"
	social.Transcode.Resolution = "1280x720"
	social.Transcode.NoUpscale = true
	social.Transcode.PixelFormat = "yuv420p"
	social.Transcode.AudioCodec = "aac"
	social.Transcode.AudioBitrate = "128k"
	social.Transcode.StripMetadata = true

	audioOnly := model.DefaultTaskConfig()
	audioOnly.Transcode.VideoCodec = "none"
	audioOnly.Transcode.AudioCodec = "aac"
	audioOnly.Transcode.AudioBitrate = "192k"
	audioOnly.Transcode.OutputExtension = ".m4a"

	gif := model.DefaultTaskConfig()
	gif.Transcode.VideoCodec = ""
	gif.Transcode.AudioCodec = "none"
	gif.Transcode.Framerate = "15"
	gif.Transcode.Resolution = "640x360"
	gif.Transcode.NoUpscale = true
	gif.Transcode.OutputExtension = ".gif"

	return []model.Preset{
		{ID: "builtin-h264-balanced", Name: "H.264 通用均衡 (CRF 23)", Description: "高兼容性 MP4 输出，适合日常分享与归档", Config: h264, IsDefault: true},
		{ID: "builtin-hevc-compact", Name: "H.265 高压缩 (CRF 26)", Description: "更小体积的 HEVC 输出，节省约 30-50% 空间", Config: hevc, IsDefault: true},
		{ID: "builtin-remux-mp4", Name: "无损换封装 Remux (.mp4)", Description: "音视频流直接拷贝 (-c copy)，秒级完成无画质损失", Config: remux, IsDefault: true},
		{ID: "builtin-social-720p", Name: "社交小体积 720p (CRF 28)", Description: "限制 720p 防放大 + 清除元数据，适合微信/Discord 发送", Config: social, IsDefault: true},
		{ID: "builtin-audio-m4a", Name: "提取 AAC 音频 (.m4a)", Description: "剥离视频画面，仅保留高质量 AAC 音频流", Config: audioOnly, IsDefault: true},
		{ID: "builtin-gif-compact", Name: "视频转 GIF (15fps)", Description: "15fps 轻量化动图输出，自动去除音轨", Config: gif, IsDefault: true},
	}
}

func presetsDir() (string, error) {
	dir, err := config.AppDataDir()
	if err != nil {
		return "", err
	}
	pdir := filepath.Join(dir, "presets")
	if err := os.MkdirAll(pdir, 0o755); err != nil {
		return "", err
	}
	return pdir, nil
}

// List returns built-in presets followed by user-saved presets.
func List() ([]model.Preset, error) {
	all := Builtins()
	dir, err := presetsDir()
	if err != nil {
		return all, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return all, nil
	}
	var custom []model.Preset
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var p model.Preset
		if err := json.Unmarshal(raw, &p); err == nil && p.ID != "" {
			custom = append(custom, p)
		}
	}
	sort.Slice(custom, func(i, j int) bool { return custom[i].Name < custom[j].Name })
	return append(all, custom...), nil
}

// Get finds a preset by ID.
func Get(id string) (model.Preset, error) {
	items, err := List()
	if err != nil {
		return model.Preset{}, err
	}
	for _, p := range items {
		if p.ID == id {
			return p, nil
		}
	}
	return model.Preset{}, fmt.Errorf("preset not found: %s", id)
}

// Save writes a user preset to disk.
func Save(p model.Preset) error {
	if p.ID == "" {
		return errors.New("preset id is required")
	}
	dir, err := presetsDir()
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, p.ID+".json"), raw, 0o644)
}

// Delete removes a user-saved preset.
func Delete(id string) error {
	for _, b := range Builtins() {
		if b.ID == id {
			return fmt.Errorf("cannot delete built-in preset: %s", id)
		}
	}
	dir, err := presetsDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, id+".json"))
}
