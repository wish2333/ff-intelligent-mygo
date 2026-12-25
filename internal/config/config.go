package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"ff-intelligent-mygo/internal/model"
)

const appDirName = "ff-intelligent-mygo"

// AppDataDir returns the cross-platform configuration/data directory.
func AppDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, appDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// SettingsPath returns the full path to settings.json.
func SettingsPath() (string, error) {
	dir, err := AppDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// Load reads settings.json, returning DefaultAppSettings if not yet created.
func Load() (model.AppSettings, error) {
	p, err := SettingsPath()
	if err != nil {
		return model.DefaultAppSettings(), err
	}
	raw, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return model.DefaultAppSettings(), nil
	}
	if err != nil {
		return model.DefaultAppSettings(), err
	}
	s := model.DefaultAppSettings()
	if err := json.Unmarshal(raw, &s); err != nil {
		return model.DefaultAppSettings(), err
	}
	if s.MaxWorkers <= 0 {
		s.MaxWorkers = 2
	}
	return s, nil
}

// Save atomically persists settings.json.
func Save(s model.AppSettings) error {
	p, err := SettingsPath()
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
