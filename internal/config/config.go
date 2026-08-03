package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	DataDirectory   string
	ConfigDirectory string
}

func Init() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dataDir := filepath.Join(homeDir, ".zca-cli")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}

	return &Config{
		DataDirectory:   dataDir,
		ConfigDirectory: dataDir,
	}, nil
}
