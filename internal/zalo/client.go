package zalo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/amrakk/zcago"
	zcaapi "github.com/amrakk/zcago/api"
	"github.com/amrakk/zcago/listener"
	"github.com/amrakk/zcago/model"

	"github.com/amrakk/zca-cli/internal/domain"
)

const requestTimeout = 30 * time.Second

type Client struct {
	zalo       zcago.Zalo
	api        zcago.API
	cookieJar  *detailedCookieJar
	listener   listener.Listener
	cancel     context.CancelFunc
	listenerWG sync.WaitGroup
	statusMu   sync.RWMutex
	status     domain.ListenerStatus
}

func New() *Client {
	jar := newDetailedCookieJar()
	httpClient := &http.Client{Jar: jar}
	return &Client{
		// zcago writes logs directly to stdout, so its logger must stay disabled while Bubble Tea owns the terminal.
		zalo:      zcago.NewZalo(zcago.WithLogging(false), zcago.WithSelfListen(true), zcago.WithHTTPClient(httpClient)),
		cookieJar: jar,
		status:    domain.ListenerOffline,
	}
}

func (c *Client) ListenerStatus() domain.ListenerStatus {
	c.statusMu.RLock()
	defer c.statusMu.RUnlock()
	return c.status
}

func (c *Client) setListenerStatus(status domain.ListenerStatus) {
	c.statusMu.Lock()
	c.status = status
	c.statusMu.Unlock()
}

func (c *Client) Authenticate(ctx context.Context, savedCredentials, qrPath string, onQR func()) error {
	var api zcago.API
	if savedCredentials != "" {
		var credentials zcago.Credentials
		if err := json.Unmarshal([]byte(savedCredentials), &credentials); err == nil && credentials.IsValid() {
			var loginErr error
			api, loginErr = retryTransient(ctx, "saved login", func(attemptCtx context.Context) (zcago.API, error) {
				return c.zalo.Login(attemptCtx, credentials)
			})
			if loginErr != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if isTransientNetworkError(loginErr) {
					return fmt.Errorf("saved login: %w", loginErr)
				}
				slog.Warn("Saved session is no longer valid; QR login required", "err", loginErr)
			}
		} else {
			slog.Warn("Saved credentials are malformed; QR login required")
		}
	}

	if api == nil {
		if onQR != nil {
			onQR()
		}
		if err := os.Remove(qrPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove stale login QR: %w", err)
		}
		slog.Info("Scan the QR code to log in", "path", qrPath)
		var err error
		api, err = c.zalo.LoginQR(ctx, &zcago.LoginQROption{QRPath: qrPath}, nil)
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
	c.api = api
	return nil
}

func (c *Client) Session(ctx context.Context) (*domain.User, string, error) {
	if c.api == nil {
		return nil, "", errors.New("get session: not authenticated")
	}
	account, err := retryTransient(ctx, "get account info", func(attemptCtx context.Context) (*zcaapi.GetAccountInfoResponse, error) {
		return c.api.GetAccountInfo(attemptCtx)
	})
	if err != nil {
		return nil, "", fmt.Errorf("get account info: %w", err)
	}
	if account == nil {
		return nil, "", errors.New("get account info: empty response")
	}
	user, err := userFromProfile(account.Profile, c.api.GetOwnID())
	if err != nil {
		return nil, "", fmt.Errorf("get account info: %w", err)
	}

	sdkContext, err := c.api.GetContext()
	if err != nil {
		return nil, "", fmt.Errorf("get SDK context: %w", err)
	}
	cookies := c.cookieJar.AllCookies()
	if len(cookies) == 0 {
		return nil, "", errors.New("save session: SDK returned no cookies")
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
		return nil, "", fmt.Errorf("encode credentials: %w", err)
	}
	return user, string(encoded), nil
}

func (c *Client) Contacts(ctx context.Context) ([]*domain.User, []*domain.Group, error) {
	if c.api == nil {
		return nil, nil, errors.New("sync contacts: not authenticated")
	}
	friends, err := retryTransient(ctx, "get friends", func(attemptCtx context.Context) (*zcaapi.GetAllFriendsResponse, error) {
		return c.api.GetAllFriends(attemptCtx, model.OffsetPaginationOptions{})
	})
	if err != nil {
		return nil, nil, fmt.Errorf("get friends: %w", err)
	}
	if friends == nil {
		return nil, nil, errors.New("get friends: empty response")
	}
	users := make([]*domain.User, 0, len(*friends))
	for _, profile := range *friends {
		user, err := userFromProfile(profile, "")
		if err != nil {
			return nil, nil, fmt.Errorf("map friend: %w", err)
		}
		users = append(users, user)
	}

	groups, err := retryTransient(ctx, "get groups", func(attemptCtx context.Context) (*zcaapi.GetAllGroupsResponse, error) {
		return c.api.GetAllGroups(attemptCtx)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("get groups: %w", err)
	}
	if groups == nil {
		return nil, nil, errors.New("get groups: empty response")
	}
	groupIDs := make([]string, 0, len(groups.GridVerMap))
	for groupID := range groups.GridVerMap {
		groupIDs = append(groupIDs, groupID)
	}
	if len(groupIDs) == 0 {
		return users, nil, nil
	}

	details, err := retryTransient(ctx, "get group info", func(attemptCtx context.Context) (*zcaapi.GetGroupInfoResponse, error) {
		return c.api.GetGroupInfo(attemptCtx, groupIDs...)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("get group info: %w", err)
	}
	if details == nil {
		return nil, nil, errors.New("get group info: empty response")
	}
	domainGroups := make([]*domain.Group, 0, len(details.GridInfoMap))
	for _, info := range details.GridInfoMap {
		group, err := groupFromInfo(info.GroupInfo)
		if err != nil {
			return nil, nil, fmt.Errorf("map group: %w", err)
		}
		domainGroups = append(domainGroups, group)
	}
	return users, domainGroups, nil
}

func (c *Client) OwnID() string {
	if c.api == nil {
		return ""
	}
	return c.api.GetOwnID()
}

func (c *Client) SendText(ctx context.Context, threadID string, threadType domain.ThreadType, text string) (string, error) {
	if c.api == nil {
		return "", errors.New("send message: not authenticated")
	}
	typeID, err := sdkThreadType(threadType)
	if err != nil {
		return "", err
	}
	response, err := c.api.SendMessage(ctx, threadID, typeID, zcaapi.MessageContent{Msg: strings.TrimSpace(text)})
	if err != nil {
		return "", fmt.Errorf("send message: %w", err)
	}
	if response == nil || response.Message == nil {
		return "", nil
	}
	return response.Message.MsgID, nil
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

func sdkThreadType(threadType domain.ThreadType) (model.ThreadType, error) {
	switch threadType {
	case domain.ThreadTypeUser:
		return model.ThreadTypeUser, nil
	case domain.ThreadTypeGroup:
		return model.ThreadTypeGroup, nil
	default:
		return 0, fmt.Errorf("unsupported thread type %d", threadType)
	}
}

func retryTransient[T any](ctx context.Context, operation string, run func(context.Context) (T, error)) (T, error) {
	var zero T
	for attempt := 1; ; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, requestTimeout)
		value, err := run(attemptCtx)
		cancel()
		if err == nil {
			return value, nil
		}
		if ctx.Err() != nil {
			return zero, ctx.Err()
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
