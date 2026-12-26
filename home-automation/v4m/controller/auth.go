package main

import (
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
)

// One shared ADMIN_KEY guards every route on both HTTP servers. API clients send
// it as "Authorization: Bearer <key>". Browsers cannot set that header on page
// loads, <img> or EventSource, so /login turns the key into a session cookie.
const (
	adminCookie = "hioto_admin"
	loginPath   = "/login" // the only public route
)

const loginPage = `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>HIOTO login</title><form method="post" action="/login">
<label for="key">Admin key</label> <input id="key" name="key" type="password" required autofocus>
<button>Masuk</button></form>`

func keyMatches(got, key string) bool {
	return key != "" && subtle.ConstantTimeCompare([]byte(got), []byte(key)) == 1
}

// requireAdmin reports whether the request carries the admin key. It fails closed
// when no key is configured.
func requireAdmin(r *http.Request, key string) bool {
	if tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return keyMatches(tok, key)
	}
	c, err := r.Cookie(adminCookie)
	if err != nil {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil || !keyMatches(string(raw), key) {
		return false
	}
	// The browser attaches the cookie by itself, so refuse other origins.
	origin := r.Header.Get("Origin")
	return origin == "" || sameHost(origin, r.Host)
}

func handleLogin(rw http.ResponseWriter, r *http.Request, key string) {
	if r.Method == http.MethodPost {
		got := r.PostFormValue("key")
		if !keyMatches(got, key) {
			http.Error(rw, "unauthorized", http.StatusUnauthorized)
			return
		}
		http.SetCookie(rw, &http.Cookie{
			Name: adminCookie, Value: base64.RawURLEncoding.EncodeToString([]byte(got)),
			Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		})
		http.Redirect(rw, r, "/", http.StatusSeeOther)
		return
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = rw.Write([]byte(loginPage))
}

// withAuth wraps a whole mux so new routes are protected by default.
func withAuth(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == loginPath:
			handleLogin(rw, r, key)
		case requireAdmin(r, key):
			next.ServeHTTP(rw, r)
		case r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept"), "text/html"):
			http.Redirect(rw, r, loginPath, http.StatusSeeOther)
		default:
			rw.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(rw, "unauthorized", http.StatusUnauthorized)
		}
	})
}
