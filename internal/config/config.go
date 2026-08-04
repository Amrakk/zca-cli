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

	return &Config{
		DataDirectory:   dataDir,
		ConfigDirectory: configDir,
	}, nil
}

func ensurePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700)
}
