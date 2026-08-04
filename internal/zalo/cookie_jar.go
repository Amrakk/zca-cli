package zalo

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"
)

// detailedCookieJar keeps the Set-Cookie fields that net/http/cookiejar omits
// from Cookies, while delegating request cookie rules to the standard jar.
type detailedCookieJar struct {
	mu      sync.Mutex
	jar     http.CookieJar
	details map[string]*http.Cookie
}

func newDetailedCookieJar() *detailedCookieJar {
	jar, _ := cookiejar.New(nil)
	return &detailedCookieJar{jar: jar, details: make(map[string]*http.Cookie)}
}

func (j *detailedCookieJar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.jar.Cookies(u)
}

func (j *detailedCookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.jar.SetCookies(u, cookies)
	for _, cookie := range cookies {
		stored := *cookie
		if stored.Domain == "" {
			stored.Domain = u.Hostname()
		}
		if stored.Path == "" {
			stored.Path = defaultCookiePath(u.Path)
		}

		domain := strings.TrimPrefix(strings.ToLower(stored.Domain), ".")
		key := domain + "\x00" + stored.Path + "\x00" + stored.Name
		if stored.MaxAge < 0 || (!stored.Expires.IsZero() && stored.Expires.Before(time.Now())) {
			delete(j.details, key)
			continue
		}
		j.details[key] = &stored
	}
}

func (j *detailedCookieJar) AllCookies() []*http.Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()

	cookies := make([]*http.Cookie, 0, len(j.details))
	for _, cookie := range j.details {
		stored := *cookie
		cookies = append(cookies, &stored)
	}
	return cookies
}

func defaultCookiePath(path string) string {
	if path == "" || path[0] != '/' {
		return "/"
	}
	if i := strings.LastIndex(path, "/"); i > 0 {
		return path[:i]
	}
	return "/"
}
