package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/amrakk/zcago"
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
		api, err = a.zalo.Login(ctx, *credentials)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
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
	account, err := api.GetAccountInfo(ctx)
	if err != nil {
		return fmt.Errorf("get account info: %w", err)
	}
	if account == nil {
		return errors.New("get account info: empty response")
	}

	user, err := userFromProfile(account.Profile, api.GetOwnID())
	if err != nil {
		return err
	}
	if err := a.services.UserService.UpsertUser(ctx, user); err != nil {
		return fmt.Errorf("save current user: %w", err)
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
	if err := a.services.LocalSessionService.UpsertLocalSession(ctx, session); err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	return nil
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
		return nil, errors.New("get account info: missing user ID")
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
