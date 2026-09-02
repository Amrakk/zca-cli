package app

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/amrakk/zca-cli/internal/db"
	"github.com/amrakk/zca-cli/internal/domain"
)

func TestAuthenticateUsesGatewayAndPersistsSession(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	gateway := &stubZalo{
		user:        domain.NewUser("global-self", "self", "Self"),
		credentials: "new-credentials",
	}
	application := New(conn, dataDir, gateway)
	t.Cleanup(func() { _ = application.Close() })

	oldSession := domain.NewLocalSession(localSessionID, "global-self", "old-credentials", 1)
	if err := application.services.LocalSessionService.UpsertLocalSession(ctx, oldSession); err != nil {
		t.Fatal(err)
	}
	if err := application.Authenticate(ctx); err != nil {
		t.Fatal(err)
	}
	if gateway.savedCredentials != "old-credentials" || gateway.qrPath != filepath.Join(dataDir, "login-qr.png") {
		t.Fatalf("gateway received credentials=%q qr=%q", gateway.savedCredentials, gateway.qrPath)
	}
	session, err := application.services.LocalSessionService.GetLocalSession(ctx, localSessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.UserID != "global-self" || session.Credentials != "new-credentials" {
		t.Fatalf("unexpected persisted session: %+v", session)
	}
}

func TestAuthenticateReportsQRLogin(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	gateway := &stubZalo{
		user: domain.NewUser("global-self", "self", "Self"), credentials: "credentials", triggerQR: true,
	}
	application := New(conn, dataDir, gateway)
	t.Cleanup(func() { _ = application.Close() })

	var qrPath string
	if err := application.AuthenticateWithQR(ctx, func(path string) { qrPath = path }); err != nil {
		t.Fatal(err)
	}
	if qrPath != filepath.Join(dataDir, "login-qr.png") {
		t.Fatalf("QR path = %q", qrPath)
	}
}

func TestSavedCredentials(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	application := newTestApp(conn, dataDir)

	credentials, err := application.savedCredentials(ctx)
	if err != nil || credentials != "" {
		t.Fatalf("missing credentials = %q, %v", credentials, err)
	}

	session := domain.NewLocalSession(localSessionID, "self", "saved-credentials", 1)
	if err := application.services.LocalSessionService.UpsertLocalSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	credentials, err = application.savedCredentials(ctx)
	if err != nil || credentials != "saved-credentials" {
		t.Fatalf("saved credentials = %q, %v", credentials, err)
	}
}

func TestPersistOutgoingText(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	application := newTestApp(conn, dataDir)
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
	application := newTestApp(conn, dataDir)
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

	message := domain.NewMessage(
		"message-3", "self", "friend", "friend", "Friend", false, domain.ThreadTypeUser, 789,
	)
	message.Data = "hello"
	if err := application.persistDomainMessage(ctx, message); err == nil {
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
	application := newTestApp(conn, dataDir)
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

func TestContactSyncStopsBeforeDatabaseClose(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	application := New(conn, dataDir, &stubZalo{contactsStarted: started})

	if !application.StartContactSync(ctx) {
		t.Fatal("first contact synchronization did not start")
	}
	if application.StartContactSync(ctx) {
		t.Fatal("duplicate contact synchronization started")
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("contact synchronization did not start")
	}

	done := make(chan error, 1)
	go func() { done <- application.Close() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("application close did not stop contact synchronization")
	}
}

func TestStatusTracksContactSyncFailure(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	conn, err := db.Connect(ctx, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	application := New(conn, dataDir, &stubZalo{
		contactsErr:   errors.New("offline"),
		listenerState: domain.ListenerConnected,
	})
	t.Cleanup(func() { _ = application.Close() })

	if !application.StartContactSync(ctx) {
		t.Fatal("contact synchronization did not start")
	}
	application.contactWG.Wait()
	status := application.Status()
	if status.Listener != domain.ListenerConnected || status.Contacts != domain.ContactSyncFailed || status.ContactError != "offline" {
		t.Fatalf("unexpected status: %+v", status)
	}
}

func newTestApp(conn *sql.DB, dataDir string) *App {
	return New(conn, dataDir, &stubZalo{})
}

type stubZalo struct {
	savedCredentials string
	qrPath           string
	user             *domain.User
	credentials      string
	contactsStarted  chan struct{}
	contactsErr      error
	listenerState    domain.ListenerStatus
	triggerQR        bool
}

func (s *stubZalo) Authenticate(_ context.Context, savedCredentials, qrPath string, onQR func()) error {
	s.savedCredentials = savedCredentials
	s.qrPath = qrPath
	if s.triggerQR && onQR != nil {
		onQR()
	}
	return nil
}

func (s *stubZalo) Session(context.Context) (*domain.User, string, error) {
	return s.user, s.credentials, nil
}

func (s *stubZalo) Contacts(ctx context.Context) ([]*domain.User, []*domain.Group, error) {
	if s.contactsStarted != nil {
		close(s.contactsStarted)
		<-ctx.Done()
		return nil, nil, ctx.Err()
	}
	return nil, nil, s.contactsErr
}
func (*stubZalo) OwnID() string { return "" }
func (*stubZalo) SendText(context.Context, string, domain.ThreadType, string) (string, error) {
	return "", nil
}
func (*stubZalo) Listen(context.Context) (<-chan *domain.Message, error) { return nil, nil }
func (s *stubZalo) ListenerStatus() domain.ListenerStatus                { return s.listenerState }
func (*stubZalo) Stop()                                                  {}
