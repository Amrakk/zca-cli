package zalo

import (
	"context"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"syscall"
	"testing"
	"time"

	"github.com/amrakk/zcago"
	zcagoconfig "github.com/amrakk/zcago/config"
	zcaerrs "github.com/amrakk/zcago/errs"
	"github.com/amrakk/zcago/model"

	"github.com/amrakk/zca-cli/internal/domain"
)

func TestErrorChainIncludesWrappedCauses(t *testing.T) {
	err := zcaerrs.WrapZCA("decode history", "listener.handleOldMessages",
		zcaerrs.WrapZCA("decompress payload", "listener.decodeEventData", errors.New("invalid gzip header")))
	if got, want := errorChain(err), "ZCAError: decode history (listener.handleOldMessages) <- ZCAError: decompress payload (listener.decodeEventData) <- invalid gzip header"; got != want {
		t.Fatalf("error chain = %q, want %q", got, want)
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

	New()

	if http.DefaultClient != defaultClient || http.DefaultClient.Jar != sentinelJar {
		t.Fatal("Zalo client installed its cookie jar on http.DefaultClient")
	}
}

func TestProfileMappersUseStableFallbacks(t *testing.T) {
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

func TestHistoricalGroupMessageMapping(t *testing.T) {
	content := "hello group"
	sdkMessage := model.NewUserMessage("self", model.TMessage{
		MsgID: "message-1", UIDFrom: "member", IDTo: "group-1",
		DName: "Member", TS: "123", Content: model.Content{String: &content},
	})

	message, err := messageFromSDK(sdkMessage, model.ThreadTypeGroup, "self")
	if err != nil {
		t.Fatal(err)
	}
	if message.ThreadID != "group-1" || message.ThreadType != domain.ThreadTypeGroup ||
		message.Data != content || message.CreatedAt != 123 {
		t.Fatalf("unexpected message: %+v", message)
	}
	if sdkType, err := sdkThreadType(message.ThreadType); err != nil || sdkType != model.ThreadTypeGroup {
		t.Fatalf("unexpected SDK thread type: %d, %v", sdkType, err)
	}
	if _, err := sdkThreadType(domain.ThreadType(2)); err == nil {
		t.Fatal("invalid domain thread type was accepted")
	}
}

func TestRetryTransientNetworkError(t *testing.T) {
	attempts := 0
	value, err := retryTransient(context.Background(), "test", func(ctx context.Context) (string, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("retry attempt has no deadline")
		}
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
