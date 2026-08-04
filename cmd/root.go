package cmd

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"

	"github.com/amrakk/zca-cli/internal/app"
	"github.com/amrakk/zca-cli/internal/config"
	"github.com/amrakk/zca-cli/internal/db"
	"github.com/amrakk/zca-cli/internal/tui"
	"github.com/amrakk/zca-cli/internal/version"
	"github.com/amrakk/zca-cli/internal/zalo"
)

var rootCmd = &cobra.Command{
	Use:   "zca",
	Short: "An unofficial Zalo CLI app",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Init()
		if err != nil {
			return err
		}
		logFile, err := openLogFile(cfg.DataDirectory)
		if err != nil {
			return err
		}
		defer func() { _ = logFile.Close() }()
		setLogOutput(io.MultiWriter(cmd.ErrOrStderr(), logFile))
		slog.Info("Logging initialized", "path", logFile.Name())

		application, err := setupApp(cmd.Context(), cfg)
		if err != nil {
			slog.Error("Failed to initialize app", "err", err)
			return err
		}
		defer func() {
			if err := application.Close(); err != nil {
				slog.Error("Failed to close app", "err", err)
			}
		}()
		if err := application.Authenticate(cmd.Context()); err != nil {
			slog.Error("Authentication failed", "err", err)
			return err
		}
		slog.Info("Authentication succeeded")
		setLogOutput(logFile)
		if err := application.StartListener(cmd.Context()); err != nil {
			slog.Warn("Message listener unavailable; live updates disabled", "err", err)
		}
		application.StartContactSync(cmd.Context())

		ui := tui.New(cmd.Context(), application)
		program := tea.NewProgram(ui, tea.WithAltScreen(), tea.WithContext(cmd.Context()))

		if _, err := program.Run(); err != nil {
			slog.Error("TUI error", "err", err)
			return err
		}
		return nil
	},
}

func Execute() {
	if err := fang.Execute(
		context.Background(),
		rootCmd,
		fang.WithVersion(version.Version),
		fang.WithNotifySignal(os.Interrupt),
	); err != nil {
		os.Exit(1)
	}
}

func setupApp(ctx context.Context, cfg *config.Config) (*app.App, error) {
	conn, err := db.Connect(ctx, cfg.DataDirectory)
	if err != nil {
		return nil, err
	}

	return app.New(conn, cfg.DataDirectory, zalo.New()), nil
}

func openLogFile(dataDir string) (*os.File, error) {
	path := filepath.Join(dataDir, "zca.log")
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("secure log file: %w", err)
	}
	return file, nil
}

func setLogOutput(writer io.Writer) {
	log.SetOutput(writer)
	slog.SetDefault(slog.New(slog.NewTextHandler(writer, nil)))
}
