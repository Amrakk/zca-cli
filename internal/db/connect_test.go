package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestConnectRunsInitialMigration(t *testing.T) {
	dataDir := t.TempDir()
	conn, err := Connect(context.Background(), dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if got := conn.Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("max open connections = %d, want 1", got)
	}

	var indexes int
	err = conn.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'index' AND name IN (
			'idx_users_local_id',
			'idx_groups_local_id',
			'idx_conversations_user_thread',
			'idx_conversations_user_last_interaction',
			'idx_local_sessions_user',
			'idx_messages_user_thread'
		)
	`).Scan(&indexes)
	if err != nil {
		t.Fatal(err)
	}
	if indexes != 6 {
		t.Fatalf("created %d indexes, want 6", indexes)
	}

	info, err := os.Stat(filepath.Join(dataDir, "zca.db"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("database mode = %o, want 600", info.Mode().Perm())
	}
}

func TestPersistenceQueries(t *testing.T) {
	ctx := context.Background()
	conn, err := Connect(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	queries := New(conn)
	oldCredentials := `{"session":"old"}`
	newCredentials := `{"session":"new"}`

	for _, session := range []UpsertLocalSessionParams{
		{ID: "default", UserID: "self", Credentials: oldCredentials, UpdatedAt: 1},
		{ID: "default", UserID: "new-self", Credentials: newCredentials, UpdatedAt: 2},
	} {
		if err := queries.UpsertLocalSession(ctx, session); err != nil {
			t.Fatal(err)
		}
	}
	session, err := queries.GetLocalSessionByUser(ctx, "new-self")
	if err != nil {
		t.Fatal(err)
	}
	if session.ID != "default" || session.Credentials != newCredentials || session.UpdatedAt != 2 {
		t.Fatalf("unexpected session: %+v", session)
	}

	for _, user := range []UpsertUserParams{
		{ID: "global-friend", LocalID: "friend", Name: "Alice", NameNormalized: "alice"},
		{ID: "global-friend", LocalID: "friend", Name: "Alice Updated", NameNormalized: "aliceupdated"},
	} {
		if err := queries.UpsertUser(ctx, user); err != nil {
			t.Fatal(err)
		}
	}
	if err := queries.UpsertGroup(ctx, UpsertGroupParams{
		ID: "global-group", LocalID: "friend", Name: "Team", NameNormalized: "team",
	}); err != nil {
		t.Fatal(err)
	}

	for _, message := range []UpsertMessageParams{
		{
			ID: "new", UserLocalID: "self", ThreadID: "friend", SenderID: "self",
			SenderName: "Me", IsSelf: true, Data: "new", CreatedAt: 20,
		},
		{
			ID: "old", UserLocalID: "self", ThreadID: "friend", SenderID: "friend",
			SenderName: "Alice", Data: "old", CreatedAt: 10,
		},
		{
			ID: "group", UserLocalID: "self", ThreadID: "friend", SenderID: "member",
			SenderName: "Member", IsGroup: 1, Data: "group", CreatedAt: 5,
		},
		{
			ID: "other-account", UserLocalID: "other", ThreadID: "friend", SenderID: "friend",
			SenderName: "Alice", Data: "other", CreatedAt: 30,
		},
		{
			ID: "new", UserLocalID: "self", ThreadID: "friend", SenderID: "self",
			SenderName: "Me", IsSelf: true, Data: "newest", CreatedAt: 20,
		},
	} {
		if err := queries.UpsertMessage(ctx, message); err != nil {
			t.Fatal(err)
		}
	}

	for _, conversation := range []UpsertConversationParams{
		{
			ID: "self:0:friend", UserLocalID: "self", ThreadID: "friend",
			LastMessageID: "new", LastInteraction: 20,
		},
		{
			ID: "self:0:friend", UserLocalID: "self", ThreadID: "friend",
			LastMessageID: "old", LastInteraction: 10,
		},
		{
			ID: "self:1:friend", UserLocalID: "self", ThreadID: "friend", ThreadType: 1,
			LastMessageID: "group", LastInteraction: 5,
		},
	} {
		if err := queries.UpsertConversation(ctx, conversation); err != nil {
			t.Fatal(err)
		}
	}

	messages, err := queries.GetMessagesByThread(ctx, GetMessagesByThreadParams{
		UserLocalID: "self", ThreadID: "friend",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].ID != "old" || messages[1].Data != "newest" {
		t.Fatalf("unexpected direct messages: %+v", messages)
	}

	latestID, err := queries.GetLatestMessageID(ctx, GetLatestMessageIDParams{UserLocalID: "self"})
	if err != nil {
		t.Fatal(err)
	}
	if latestID != "new" {
		t.Fatalf("latest message = %q, want new", latestID)
	}

	chats, err := queries.GetChatsByUser(ctx, "self")
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 2 || chats[0].Name != "Alice Updated" || chats[0].LastMessage != "newest" || chats[1].Name != "Team" {
		t.Fatalf("unexpected chats: %+v", chats)
	}

	invalid := UpsertMessageParams{
		ID: "invalid", UserLocalID: "self", ThreadID: "friend", SenderID: "friend", IsGroup: 2,
	}
	if err := queries.UpsertMessage(ctx, invalid); err == nil {
		t.Fatal("invalid thread type was accepted")
	}
}

func TestGetMessagesByThreadReturnsNewest200InOrder(t *testing.T) {
	ctx := context.Background()
	conn, err := Connect(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	queries := New(tx)
	for i := range 205 {
		id := fmt.Sprintf("message-%03d", i)
		if err := queries.UpsertMessage(ctx, UpsertMessageParams{
			ID: id, UserLocalID: "self", ThreadID: "friend", SenderID: "friend", CreatedAt: int64(i),
		}); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	messages, err := New(conn).GetMessagesByThread(ctx, GetMessagesByThreadParams{
		UserLocalID: "self", ThreadID: "friend",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 200 || messages[0].ID != "message-005" || messages[199].ID != "message-204" {
		t.Fatalf("unexpected bounded messages: count=%d first=%q last=%q", len(messages), messages[0].ID, messages[len(messages)-1].ID)
	}
}
