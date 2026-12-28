package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func status(h http.Handler, method, path string, header ...string) int {
	req := httptest.NewRequest(method, path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	return rw.Code
}

var okHandler = http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {})

func TestWithAuthProtectsEveryRoute(t *testing.T) {
	h := withAuth("k-test", okHandler)
	for _, path := range []string{"/", "/api/clean", "/api/control", "/api/devices/x/qr.png", "/events", "/api/ws"} {
		for name, c := range map[string]struct {
			auth string
			want int
		}{
			"no header": {"", 401},
			"wrong key": {"Bearer nope", 401},
			"no scheme": {"k-test", 401},
			"correct":   {"Bearer k-test", 200},
		} {
			if got := status(h, http.MethodPost, path, "Authorization", c.auth); got != c.want {
				t.Errorf("%s %s: got %d want %d", path, name, got, c.want)
			}
		}
	}
}

func TestWithAuthFailsClosedWithoutKey(t *testing.T) {
	if got := status(withAuth("", okHandler), http.MethodPost, "/api/clean", "Authorization", "Bearer "); got != 401 {
		t.Fatalf("got %d", got)
	}
}

func TestLoginCookie(t *testing.T) {
	h := withAuth("k-test", okHandler)
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(url.Values{"key": {"k-test"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	cookies := rw.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatalf("no session cookie: %v", cookies)
	}
	cookie := cookies[0].Name + "=" + cookies[0].Value

	if got := status(h, http.MethodGet, "/events", "Cookie", cookie); got != 200 {
		t.Errorf("cookie: got %d", got)
	}
	if got := status(h, http.MethodPost, "/api/clean", "Cookie", cookie, "Origin", "http://evil.test"); got != 401 {
		t.Errorf("foreign origin: got %d", got)
	}
	if got := status(h, http.MethodGet, "/", "Accept", "text/html"); got != http.StatusSeeOther {
		t.Errorf("browser without session: got %d", got)
	}
}

func TestWebSocketRequiresKey(t *testing.T) {
	db := testAuthDB(t)
	srv := httptest.NewServer(withAuth("k-test", handleWS(db, func(string, float64) {})))
	defer srv.Close()
	u := "ws" + strings.TrimPrefix(srv.URL, "http")

	if _, resp, err := websocket.DefaultDialer.Dial(u, nil); err == nil || resp.StatusCode != 401 {
		t.Fatalf("dial without key: %v", err)
	}
	conn, _, err := websocket.DefaultDialer.Dial(u, http.Header{"Authorization": {"Bearer k-test"}})
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
}

func testAuthDB(t *testing.T) *DB {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
