package db

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"path/filepath"
	"strings"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

//go:embed migrations/00001_initial_schema.sql
var initialSchema string

func Connect(ctx context.Context, dataDir string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite3", filepath.Join(dataDir, "zca.db"))
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	ready := false
	defer func() {
		if !ready {
			_ = conn.Close()
		}
	}()

	if err := conn.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	if err := runInitialMigration(ctx, conn); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	ready = true
	return conn, nil
}

// ponytail: one embedded migration is enough; add a migration runner with the second schema version.
func runInitialMigration(ctx context.Context, conn *sql.DB) error {
	schema, _, found := strings.Cut(initialSchema, "-- +goose Down")
	if !found {
		return fmt.Errorf("initial migration has no down marker")
	}

	_, err := conn.ExecContext(ctx, schema)
	return err
}
