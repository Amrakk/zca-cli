package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	DataDirectory   string
	ConfigDirectory string
	TUI             TUIConfig
}

type TUIConfig struct {
	SidebarWidth    int                 `json:"sidebar_width"`
	WideLayoutWidth int                 `json:"wide_layout_width"`
	Keys            map[string][]string `json:"keys"`
}

func Init() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dataDir := filepath.Join(homeDir, ".zca-cli")
	if err := ensurePrivateDirectory(dataDir); err != nil {
		return nil, err
	}
	configHome, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	configDir := filepath.Join(configHome, "zca-cli")
	if err := ensurePrivateDirectory(configDir); err != nil {
		return nil, err
	}
	tuiConfig, err := loadTUIConfig(filepath.Join(configDir, "config.json"))
	if err != nil {
		return nil, err
	}

	return &Config{
		DataDirectory:   dataDir,
		ConfigDirectory: configDir,
		TUI:             tuiConfig,
	}, nil
}

func loadTUIConfig(path string) (TUIConfig, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return TUIConfig{}, nil
	}
	if err != nil {
		return TUIConfig{}, fmt.Errorf("read config: %w", err)
	}
	var config TUIConfig
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return TUIConfig{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return TUIConfig{}, fmt.Errorf("parse %s: trailing data", path)
	}
	if config.SidebarWidth < 0 || config.WideLayoutWidth < 0 {
		return TUIConfig{}, errors.New("sidebar_width and wide_layout_width cannot be negative")
	}
	if config.WideLayoutWidth > 0 && config.WideLayoutWidth < 60 {
		return TUIConfig{}, errors.New("wide_layout_width must be at least 60")
	}
	for action, keys := range config.Keys {
		if !validKeyActions[action] {
			return TUIConfig{}, fmt.Errorf("unknown key action %q", action)
		}
		for _, configuredKey := range keys {
			if strings.TrimSpace(configuredKey) == "" {
				return TUIConfig{}, fmt.Errorf("key action %q contains an empty key", action)
			}
		}
	}
	return config, nil
}

var validKeyActions = map[string]bool{
	"up": true, "down": true, "page_up": true, "page_down": true,
	"first": true, "last": true, "open": true, "compose": true,
	"send": true, "back": true, "search": true, "apply": true,
	"retry": true, "help": true, "next_pane": true, "previous_pane": true, "quit": true,
}

func ensurePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700)
}
