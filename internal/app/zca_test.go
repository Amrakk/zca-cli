package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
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
