package cmd

import (
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogFilePersistsPrivately(t *testing.T) {
	previousLogWriter, previousSlog := log.Writer(), slog.Default()
	defer func() {
		log.SetOutput(previousLogWriter)
		slog.SetDefault(previousSlog)
	}()

	dir := t.TempDir()
	file, err := openLogFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	setLogOutput(file)
	slog.Info("persisted runtime log")
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "zca.log")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "persisted runtime log") || info.Mode().Perm() != 0o600 {
		t.Fatalf("log=%q permissions=%o", data, info.Mode().Perm())
	}
}
