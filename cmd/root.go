package cmd

import (
	"context"
	"log/slog"
	"os"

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
		application, err := setupApp(cmd.Context())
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

func setupApp(ctx context.Context) (*app.App, error) {
	cfg, err := config.Init()
	if err != nil {
		return nil, err
	}

	conn, err := db.Connect(ctx, cfg.DataDirectory)
	if err != nil {
		return nil, err
	}

	return app.New(conn, cfg.DataDirectory, zalo.New()), nil
}
