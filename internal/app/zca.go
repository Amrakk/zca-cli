package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/amrakk/zca-cli/internal/domain"
)

const localSessionID = "default"

// Authenticate restores the saved session or starts QR login on first use.
func (a *App) Authenticate(ctx context.Context) error {
	return a.AuthenticateWithQR(ctx, nil)
}

// AuthenticateWithQR calls onQR when saved credentials cannot be used and QR login begins.
func (a *App) AuthenticateWithQR(ctx context.Context, onQR func(string)) error {
	credentials, err := a.savedCredentials(ctx)
	if err != nil {
		return err
	}
	qrPath := filepath.Join(a.dataDir, "login-qr.png")
	if err := a.zalo.Authenticate(ctx, credentials, qrPath, func() {
		if onQR != nil {
			onQR(qrPath)
		}
	}); err != nil {
		return err
	}
	return a.persistAccount(ctx)
}

func (a *App) savedCredentials(ctx context.Context) (string, error) {
	session, err := a.services.LocalSessionService.GetLocalSession(ctx, localSessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("load saved session: %w", err)
	}
	return session.Credentials, nil
}

func (a *App) persistAccount(ctx context.Context) error {
	user, credentials, err := a.zalo.Session(ctx)
	if err != nil {
		return err
	}
	if user == nil || credentials == "" {
		return errors.New("save account: incomplete Zalo session")
	}

	session := domain.NewLocalSession(localSessionID, user.ID, credentials, time.Now().UnixMilli())
	return a.withTx(ctx, func(services Services) error {
		if err := services.UserService.UpsertUser(ctx, user); err != nil {
			return fmt.Errorf("save current user: %w", err)
		}
		if err := services.LocalSessionService.UpsertLocalSession(ctx, session); err != nil {
			return fmt.Errorf("save session: %w", err)
		}
		return nil
	})
}

// SyncContacts refreshes the local friend and group directory.
// ponytail: full startup sync is enough for MVP; use Zalo version maps when startup latency matters.
func (a *App) SyncContacts(ctx context.Context) error {
	users, groups, err := a.zalo.Contacts(ctx)
	if err != nil {
		return err
	}
	if err := a.persistContacts(ctx, users, groups); err != nil {
		return err
	}
	slog.Info("Contacts synchronized", "friends", len(users), "groups", len(groups))
	return nil
}

func (a *App) StartContactSync(ctx context.Context) bool {
	a.statusMu.Lock()
	if a.contactStatus == domain.ContactSyncRunning {
		a.statusMu.Unlock()
		return false
	}
	syncCtx, cancel := context.WithCancel(ctx)
	a.contactCancel = cancel
	a.contactStatus = domain.ContactSyncRunning
	a.contactError = ""
	a.contactWG.Add(1)
	a.statusMu.Unlock()
	go func() {
		defer a.contactWG.Done()
		if err := a.SyncContacts(syncCtx); err != nil {
			if syncCtx.Err() == nil {
				a.setContactStatus(domain.ContactSyncFailed, err)
				slog.Warn("Contact synchronization failed; using cached contacts", "err", err)
			} else {
				a.setContactStatus(domain.ContactSyncIdle, nil)
			}
			return
		}
		a.setContactStatus(domain.ContactSyncDone, nil)
	}()
	return true
}

func (a *App) persistContacts(ctx context.Context, users []*domain.User, groups []*domain.Group) error {
	return a.withTx(ctx, func(services Services) error {
		for _, user := range users {
			if err := services.UserService.UpsertUser(ctx, user); err != nil {
				return fmt.Errorf("save friend %s: %w", user.LocalID, err)
			}
		}
		for _, group := range groups {
			if err := services.GroupService.UpsertGroup(ctx, group); err != nil {
				return fmt.Errorf("save group %s: %w", group.LocalID, err)
			}
		}
		return nil
	})
}

func (a *App) ListChats(ctx context.Context) ([]*domain.Chat, error) {
	if a.zalo.OwnID() == "" {
		return nil, errors.New("list chats: not authenticated")
	}
	return a.services.ConversationService.GetChatsByUser(ctx, a.zalo.OwnID())
}

func (a *App) ListMessages(ctx context.Context, chat *domain.Chat) ([]*domain.Message, error) {
	threadType, err := chatThreadType(chat)
	if err != nil {
		return nil, err
	}
	return a.services.MessageService.GetMessagesByThread(
		ctx,
		chat.UserLocalID,
		chat.ThreadID,
		threadType,
	)
}

func (a *App) SendText(ctx context.Context, chat *domain.Chat, text string) error {
	threadType, err := chatThreadType(chat)
	if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("send message: empty text")
	}
	messageID, err := a.zalo.SendText(ctx, chat.ThreadID, threadType, text)
	if err != nil {
		return err
	}
	if messageID == "" {
		slog.Warn("Sent message response had no message ID; waiting for listener persistence")
		return nil
	}
	if err := a.persistOutgoingText(
		ctx,
		chat,
		a.zalo.OwnID(),
		messageID,
		text,
		time.Now().UnixMilli(),
	); err != nil {
		// The remote send succeeded, so reporting failure would invite a duplicate retry.
		slog.Error("Sent message but failed to persist it; waiting for listener reconciliation", "err", err)
	}
	return nil
}

func (a *App) persistOutgoingText(
	ctx context.Context,
	chat *domain.Chat,
	ownID, messageID, text string,
	createdAt int64,
) error {
	threadType, err := chatThreadType(chat)
	if err != nil {
		return err
	}
	if ownID == "" || messageID == "" {
		return errors.New("outgoing message has missing account or message ID")
	}
	message := domain.NewMessage(
		messageID,
		ownID,
		chat.ThreadID,
		ownID,
		"",
		true,
		threadType,
		createdAt,
	)
	message.Data = text
	return a.persistDomainMessage(ctx, message)
}

func chatThreadType(chat *domain.Chat) (domain.ThreadType, error) {
	if chat == nil {
		return 0, errors.New("chat is nil")
	}
	if !chat.ThreadType.IsValid() {
		return 0, fmt.Errorf("unsupported thread type %d", chat.ThreadType)
	}
	return chat.ThreadType, nil
}
