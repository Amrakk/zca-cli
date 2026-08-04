package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/amrakk/zcago"
	zcaapi "github.com/amrakk/zcago/api"
	"github.com/amrakk/zcago/model"

	"github.com/amrakk/zca-cli/internal/domain"
)

const localSessionID = "default"

// Authenticate restores the saved session or starts QR login on first use.
func (a *App) Authenticate(ctx context.Context) error {
	credentials, err := a.savedCredentials(ctx)
	if err != nil {
		return err
	}

	var api zcago.API
	if credentials != nil {
		api, err = retryTransient(ctx, "saved login", func() (zcago.API, error) {
			return a.zalo.Login(ctx, *credentials)
		})
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if isTransientNetworkError(err) {
				return fmt.Errorf("saved login: %w", err)
			}
			slog.Warn("Saved session is no longer valid; QR login required", "err", err)
		}
	}

	if api == nil {
		qrPath := filepath.Join(a.dataDir, "login-qr.png")
		if err := os.Remove(qrPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove stale login QR: %w", err)
		}

		slog.Info("Scan the QR code to log in", "path", qrPath)
		api, err = a.zalo.LoginQR(ctx, &zcago.LoginQROption{QRPath: qrPath}, nil)
		if removeErr := os.Remove(qrPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			slog.Warn("Failed to remove login QR", "err", removeErr)
		}
		if err != nil {
			return fmt.Errorf("QR login: %w", err)
		}
	}
	if api == nil {
		return errors.New("authentication returned no API client")
	}

	if err := a.persistAccount(ctx, api); err != nil {
		return err
	}
	a.api = api
	return nil
}

func (a *App) savedCredentials(ctx context.Context) (*zcago.Credentials, error) {
	session, err := a.services.LocalSessionService.GetLocalSession(ctx, localSessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load saved session: %w", err)
	}

	var credentials zcago.Credentials
	if err := json.Unmarshal([]byte(session.Credentials), &credentials); err != nil || !credentials.IsValid() {
		slog.Warn("Saved credentials are malformed; QR login required")
		return nil, nil
	}
	return &credentials, nil
}

func (a *App) persistAccount(ctx context.Context, api zcago.API) error {
	account, err := retryTransient(ctx, "get account info", func() (*zcaapi.GetAccountInfoResponse, error) {
		return api.GetAccountInfo(ctx)
	})
	if err != nil {
		return fmt.Errorf("get account info: %w", err)
	}
	if account == nil {
		return errors.New("get account info: empty response")
	}

	user, err := userFromProfile(account.Profile, api.GetOwnID())
	if err != nil {
		return fmt.Errorf("get account info: %w", err)
	}

	sdkContext, err := api.GetContext()
	if err != nil {
		return fmt.Errorf("get SDK context: %w", err)
	}
	cookies := a.cookieJar.AllCookies()
	if len(cookies) == 0 {
		return errors.New("save session: SDK returned no cookies")
	}

	language := sdkContext.Language()
	credentials := zcago.NewCredentials(
		sdkContext.IMEI(),
		zcago.NewHTTPCookie(cookies),
		sdkContext.UserAgent(),
		&language,
	)
	encoded, err := json.Marshal(credentials)
	if err != nil {
		return fmt.Errorf("encode credentials: %w", err)
	}

	session := domain.NewLocalSession(localSessionID, user.ID, string(encoded), time.Now().UnixMilli())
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
	if a.api == nil {
		return errors.New("sync contacts: not authenticated")
	}

	friends, err := retryTransient(ctx, "get friends", func() (*zcaapi.GetAllFriendsResponse, error) {
		return a.api.GetAllFriends(ctx, model.OffsetPaginationOptions{})
	})
	if err != nil {
		return fmt.Errorf("get friends: %w", err)
	}
	if friends == nil {
		return errors.New("get friends: empty response")
	}
	users := make([]*domain.User, 0, len(*friends))
	for _, profile := range *friends {
		user, err := userFromProfile(profile, "")
		if err != nil {
			return fmt.Errorf("map friend: %w", err)
		}
		users = append(users, user)
	}

	groups, err := retryTransient(ctx, "get groups", func() (*zcaapi.GetAllGroupsResponse, error) {
		return a.api.GetAllGroups(ctx)
	})
	if err != nil {
		return fmt.Errorf("get groups: %w", err)
	}
	if groups == nil {
		return errors.New("get groups: empty response")
	}

	groupIDs := make([]string, 0, len(groups.GridVerMap))
	for groupID := range groups.GridVerMap {
		groupIDs = append(groupIDs, groupID)
	}
	if len(groupIDs) == 0 {
		if err := a.persistContacts(ctx, users, nil); err != nil {
			return err
		}
		slog.Info("Contacts synchronized", "friends", len(*friends), "groups", 0)
		return nil
	}

	groupDetails, err := retryTransient(ctx, "get group info", func() (*zcaapi.GetGroupInfoResponse, error) {
		return a.api.GetGroupInfo(ctx, groupIDs...)
	})
	if err != nil {
		return fmt.Errorf("get group info: %w", err)
	}
	if groupDetails == nil {
		return errors.New("get group info: empty response")
	}
	domainGroups := make([]*domain.Group, 0, len(groupDetails.GridInfoMap))
	for _, info := range groupDetails.GridInfoMap {
		group, err := groupFromInfo(info.GroupInfo)
		if err != nil {
			return fmt.Errorf("map group: %w", err)
		}
		domainGroups = append(domainGroups, group)
	}
	if err := a.persistContacts(ctx, users, domainGroups); err != nil {
		return err
	}

	slog.Info("Contacts synchronized", "friends", len(*friends), "groups", len(groupDetails.GridInfoMap))
	return nil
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
	if a.api == nil {
		return nil, errors.New("list chats: not authenticated")
	}
	return a.services.ConversationService.GetChatsByUser(ctx, a.api.GetOwnID())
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
		int64(threadType),
	)
}

func (a *App) SendText(ctx context.Context, chat *domain.Chat, text string) error {
	if a.api == nil {
		return errors.New("send message: not authenticated")
	}
	threadType, err := chatThreadType(chat)
	if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("send message: empty text")
	}
	response, err := a.api.SendMessage(ctx, chat.ThreadID, threadType, zcaapi.MessageContent{Msg: text})
	if err != nil {
		return fmt.Errorf("send message: %w", err)
	}
	if response == nil || response.Message == nil || response.Message.MsgID == "" {
		slog.Warn("Sent message response had no message ID; waiting for listener persistence")
		return nil
	}
	if err := a.persistOutgoingText(
		ctx,
		chat,
		a.api.GetOwnID(),
		response.Message.MsgID,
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
		int64(threadType),
		createdAt,
	)
	message.SetData(text)
	return a.persistDomainMessage(ctx, message, threadType)
}

func chatThreadType(chat *domain.Chat) (model.ThreadType, error) {
	if chat == nil {
		return 0, errors.New("chat is nil")
	}
	threadType := model.ThreadType(chat.ThreadType)
	if threadType != model.ThreadTypeUser && threadType != model.ThreadTypeGroup {
		return 0, fmt.Errorf("unsupported thread type %d", chat.ThreadType)
	}
	return threadType, nil
}

func userFromProfile(profile model.User, ownID string) (*domain.User, error) {
	localID := profile.UserId
	if localID == "" {
		localID = ownID
	}
	id := profile.GlobalId
	if id == "" {
		id = localID
	}
	if id == "" || localID == "" {
		return nil, errors.New("missing user ID")
	}

	name := profile.DisplayName
	if name == "" {
		name = profile.ZaloName
	}
	if name == "" {
		name = localID
	}

	user := domain.NewUser(id, localID, name)
	if profile.Avatar != "" {
		user.SetAvatar(profile.Avatar)
	}
	if profile.PhoneNumber != "" {
		user.SetPhoneNumber(profile.PhoneNumber)
	}
	user.SetGender(int64(profile.Gender))
	return user, nil
}

func groupFromInfo(info model.GroupInfo) (*domain.Group, error) {
	localID := info.GroupID
	id := info.GlobalID
	if id == "" {
		id = localID
	}
	if id == "" || localID == "" {
		return nil, errors.New("missing group ID")
	}

	name := info.Name
	if name == "" {
		name = localID
	}
	group := domain.NewGroup(id, localID, name)
	avatar := info.Avatar
	if avatar == "" {
		avatar = info.FullAvatar
	}
	if avatar != "" {
		group.SetAvatar(avatar)
	}
	return group, nil
}

func retryTransient[T any](ctx context.Context, operation string, run func() (T, error)) (T, error) {
	var zero T
	for attempt := 1; ; attempt++ {
		value, err := run()
		if err == nil {
			return value, nil
		}
		if attempt == 3 || !isTransientNetworkError(err) {
			return zero, err
		}
		slog.Warn("Transient Zalo request failed; retrying", "operation", operation, "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func isTransientNetworkError(err error) bool {
	if errors.Is(err, syscall.ECONNRESET) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}
