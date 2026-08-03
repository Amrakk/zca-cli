package db

import (
	"context"
	"testing"
)

func TestConnectRunsInitialMigration(t *testing.T) {
	conn, err := Connect(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	var indexes int
	err = conn.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'index' AND name IN (
			'idx_users_local_id',
			'idx_groups_local_id',
			'idx_conversations_user_thread',
			'idx_conversations_user_last_interaction',
			'idx_local_sessions_user',
			'idx_messages_user_thread',
			'idx_messages_thread'
		)
	`).Scan(&indexes)
	if err != nil {
		t.Fatal(err)
	}
	if indexes != 7 {
		t.Fatalf("created %d indexes, want 7", indexes)
	}
}
