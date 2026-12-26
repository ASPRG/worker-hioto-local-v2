package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func codeOf(h http.Handler, method, url, body string) int {
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, httptest.NewRequest(method, url, strings.NewReader(body)))
	return rw.Code
}

func TestFailedWritesAreNotReportedAsSuccess(t *testing.T) {
	db, reg := testDB(t), newRegistry()
	mux := http.NewServeMux()
	registerWebHandlers(mux, db, func(string, float64) {}, reg)
	_ = db.Close()

	register := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { hiotoRegisterDevice(rw, r, db, reg) })
	for name, code := range map[string]int{
		"hioto register": codeOf(register, http.MethodPost, "/api/device", `{"guid":"X"}`),
		"web register":   codeOf(mux, http.MethodPost, "/api/register-device", `{"guid":"X"}`),
		"web revoke":     codeOf(mux, http.MethodPost, "/api/revoke-device/X", ""),
	} {
		if code != http.StatusInternalServerError {
			t.Errorf("%s: status %d, want 500", name, code)
		}
	}
}
