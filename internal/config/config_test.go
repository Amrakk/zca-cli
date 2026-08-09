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

func TestInitLoadsTUIConfig(t *testing.T) {
	home := t.TempDir()
	configHome := t.TempDir()
	configDir := filepath.Join(configHome, "zca-cli")
	if err := os.Mkdir(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{
  "sidebar_width": 40,
  "wide_layout_width": 90,
  "keys": {"quit": ["ctrl+q"]}
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)

	cfg, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TUI.SidebarWidth != 40 || cfg.TUI.WideLayoutWidth != 90 || cfg.TUI.Keys["quit"][0] != "ctrl+q" {
		t.Fatalf("unexpected TUI config: %+v", cfg.TUI)
	}
}

func TestTUIConfigRejectsUnknownKeyAction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"keys":{"typo":["q"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTUIConfig(path); err == nil {
		t.Fatal("unknown key action was accepted")
	}
}
