package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsurePrivateDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateDirectory(path); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("directory mode = %o, want 700", info.Mode().Perm())
	}
}

func TestInitUsesSeparateDataAndConfigDirectories(t *testing.T) {
	home := t.TempDir()
	configHome := filepath.Join(t.TempDir(), "config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)

	cfg, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataDirectory != filepath.Join(home, ".zca-cli") {
		t.Fatalf("data directory = %q", cfg.DataDirectory)
	}
	if cfg.ConfigDirectory != filepath.Join(configHome, "zca-cli") {
		t.Fatalf("config directory = %q", cfg.ConfigDirectory)
	}
	if cfg.DataDirectory == cfg.ConfigDirectory {
		t.Fatal("data and config directories are not separate")
	}
}
