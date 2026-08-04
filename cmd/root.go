package cmd

import (
	"context"
	"fmt"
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
		testDB, _ := cmd.Flags().GetBool("test-db")
		if testDB {
			return testDatabase(cmd)
		}

		application, err := setupApp(cmd)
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
		if err := application.SyncContacts(cmd.Context()); err != nil {
			slog.Warn("Contact synchronization failed; using cached contacts", "err", err)
		}
		if err := application.StartListener(cmd.Context()); err != nil {
			slog.Warn("Message listener unavailable; live updates disabled", "err", err)
		}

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

func init() {
	rootCmd.Flags().Bool("test-db", false, "Test database initialization and exit")
}

func setupApp(cmd *cobra.Command) (*app.App, error) {
	ctx := cmd.Context()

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

func testDatabase(cmd *cobra.Command) error {
	ctx := cmd.Context()

	cfg, err := config.Init()
	if err != nil {
		return fmt.Errorf("failed to init config: %w", err)
	}

	slog.Info("Data directory", "path", cfg.DataDirectory)

	conn, err := db.Connect(ctx, cfg.DataDirectory)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.Error("Failed to close database connection", "error", err)
		}
	}()

	slog.Info("Database initialized successfully")

	// Check if tables exist
	rows, err := conn.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table'")
	if err != nil {
		return fmt.Errorf("failed to query tables: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			slog.Error("Failed to close rows", "error", err)
		}
	}()

	slog.Info("Tables found:")
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("failed to scan table name: %w", err)
		}
		slog.Info("Table", "name", name)
	}

	return rows.Err()
}
