package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"syscall"
	"testing"
	"time"

	"github.com/amrakk/zcago"
	zcagoconfig "github.com/amrakk/zcago/config"
	"github.com/amrakk/zcago/model"

	"github.com/amrakk/zca-cli/internal/db"
	"github.com/amrakk/zca-cli/internal/domain"
)

func TestSavedCredentials(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	application := New(conn, dataDir)
	credentials, err := application.savedCredentials(ctx)
	if err != nil || credentials != nil {
		t.Fatalf("missing credentials = %+v, %v", credentials, err)
	}

	session := domain.NewLocalSession(localSessionID, "self", "not-json", 1)
	if err := application.services.LocalSessionService.UpsertLocalSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	credentials, err = application.savedCredentials(ctx)
	if err != nil || credentials != nil {
		t.Fatalf("malformed credentials = %+v, %v", credentials, err)
	}

	encoded, err := json.Marshal(zcago.Credentials{IMEI: "imei", UserAgent: "agent"})
	if err != nil {
		t.Fatal(err)
	}
	session.UpdateCredentials(string(encoded), 2)
	if err := application.services.LocalSessionService.UpsertLocalSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	credentials, err = application.savedCredentials(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if credentials == nil || credentials.IMEI != "imei" || credentials.UserAgent != "agent" {
		t.Fatalf("unexpected credentials: %+v", credentials)
	}
}

func TestNewDoesNotMutateDefaultHTTPClient(t *testing.T) {
	originalDefaultClient := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = originalDefaultClient })
	sentinelJar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defaultClient := &http.Client{Jar: sentinelJar}
	http.DefaultClient = defaultClient

	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	application := New(conn, dataDir)
	t.Cleanup(func() { _ = application.Close() })

	if http.DefaultClient != defaultClient || http.DefaultClient.Jar != sentinelJar {
		t.Fatal("application installed its cookie jar on http.DefaultClient")
	}
}

func TestUserFromProfileUsesStableFallbacks(t *testing.T) {
	user, err := userFromProfile(model.User{ZaloName: "Me"}, "local-self")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != "local-self" || user.LocalID != "local-self" || user.Name != "Me" {
		t.Fatalf("unexpected user: %+v", user)
	}

	group, err := groupFromInfo(model.GroupInfo{GroupID: "local-group", FullAvatar: "avatar"})
	if err != nil {
		t.Fatal(err)
	}
	if group.ID != "local-group" || group.LocalID != "local-group" || group.Name != "local-group" ||
		group.Avatar == nil || *group.Avatar != "avatar" {
		t.Fatalf("unexpected group: %+v", group)
	}
}

func TestDetailedCookieJarPreservesCrossDomainLoginCookie(t *testing.T) {
	jar := newDetailedCookieJar()
	source := &url.URL{Scheme: "https", Host: "id.zalo.me", Path: "/account/login"}
	expires := time.Now().Add(time.Hour).Truncate(time.Second)
	jar.SetCookies(source, []*http.Cookie{{
		Name: "zpsid", Value: "secret", Domain: ".zalo.me", Path: "/",
		Expires: expires, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}})

	cookies := jar.AllCookies()
	if len(cookies) != 1 {
		t.Fatalf("captured %d cookies, want 1", len(cookies))
	}
	if cookie := cookies[0]; cookie.Domain != ".zalo.me" || cookie.Path != "/" ||
		!cookie.Secure || !cookie.HttpOnly || !cookie.Expires.Equal(expires) {
		t.Fatalf("cookie details were lost: %+v", cookie)
	}

	restored, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	union := zcago.NewHTTPCookie(cookies)
	union.BuildCookieJar(&zcagoconfig.DefaultURL, restored)
	loginURL := &url.URL{Scheme: "https", Host: "wpa.chat.zalo.me"}
	if got := restored.Cookies(loginURL); len(got) != 1 || got[0].Name != "zpsid" {
		t.Fatalf("restored login cookies: %+v", got)
	}
}

func TestPersistHistoricalGroupMessage(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	application := New(conn, dataDir)
	t.Cleanup(func() { _ = application.Close() })

	content := "hello group"
	message := model.NewUserMessage("self", model.TMessage{
		MsgID: "message-1", UIDFrom: "member", IDTo: "group-1",
		DName: "Member", TS: "123", Content: model.Content{String: &content},
	})
	if err := application.persistMessage(ctx, message, model.ThreadTypeGroup, "self"); err != nil {
		t.Fatal(err)
	}

	stored, err := application.services.MessageService.GetMessage(ctx, "message-1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.ThreadID != "group-1" || stored.IsGroup != 1 || stored.Data != content || stored.CreatedAt != 123 {
		t.Fatalf("unexpected message: %+v", stored)
	}
	conversation, err := application.services.ConversationService.GetConversation(ctx, "self:1:group-1")
	if err != nil {
		t.Fatal(err)
	}
	if conversation.LastMessageID != "message-1" || conversation.LastInteraction != 123 {
		t.Fatalf("unexpected conversation: %+v", conversation)
	}
}

func TestPersistOutgoingText(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	application := New(conn, dataDir)
	t.Cleanup(func() { _ = application.Close() })

	chat := &domain.Chat{ID: "chat-1", UserLocalID: "self", ThreadID: "friend-1"}
	if err := application.persistOutgoingText(ctx, chat, "self", "message-2", "hello", 456); err != nil {
		t.Fatal(err)
	}

	message, err := application.services.MessageService.GetMessage(ctx, "message-2")
	if err != nil {
		t.Fatal(err)
	}
	if !message.IsSelf || message.Data != "hello" || message.CreatedAt != 456 {
		t.Fatalf("unexpected message: %+v", message)
	}
	conversation, err := application.services.ConversationService.GetConversation(ctx, "self:0:friend-1")
	if err != nil {
		t.Fatal(err)
	}
	if conversation.LastMessageID != "message-2" || conversation.LastInteraction != 456 {
		t.Fatalf("unexpected conversation: %+v", conversation)
	}
}

func TestPersistDomainMessageRollsBackWhenConversationFails(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	application := New(conn, dataDir)
	t.Cleanup(func() { _ = application.Close() })

	if _, err := conn.ExecContext(ctx, `
		CREATE TRIGGER fail_conversation
		BEFORE INSERT ON conversations
		BEGIN
			SELECT RAISE(ABORT, 'forced conversation failure');
		END;
	`); err != nil {
		t.Fatal(err)
	}

	message := domain.NewMessage("message-3", "self", "friend", "friend", "Friend", false, 0, 789)
	message.SetData("hello")
	if err := application.persistDomainMessage(ctx, message, model.ThreadTypeUser); err == nil {
		t.Fatal("save message succeeded despite conversation failure")
	}

	var count int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM messages WHERE id = ?", message.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("message was not rolled back: count = %d", count)
	}
}

func TestPersistContactsRollsBackBatch(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	application := New(conn, dataDir)
	t.Cleanup(func() { _ = application.Close() })

	if _, err := conn.ExecContext(ctx, `
		CREATE TRIGGER fail_group
		BEFORE INSERT ON groups
		BEGIN
			SELECT RAISE(ABORT, 'forced group failure');
		END;
	`); err != nil {
		t.Fatal(err)
	}

	user := domain.NewUser("global-friend", "friend", "Friend")
	group := domain.NewGroup("global-group", "group", "Group")
	if err := application.persistContacts(ctx, []*domain.User{user}, []*domain.Group{group}); err == nil {
		t.Fatal("save contacts succeeded despite group failure")
	}

	var count int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE local_id = ?", user.LocalID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("contact batch was not rolled back: count = %d", count)
	}
}

func TestRetryTransientNetworkError(t *testing.T) {
	attempts := 0
	value, err := retryTransient(context.Background(), "test", func() (string, error) {
		attempts++
		if attempts == 1 {
			return "", syscall.ECONNRESET
		}
		return "connected", nil
	})
	if err != nil || value != "connected" || attempts != 2 {
		t.Fatalf("value=%q attempts=%d err=%v", value, attempts, err)
	}
}
