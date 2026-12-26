package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func testDB(t *testing.T) *DB {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func serve(h http.Handler, method, url, body string) {
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, url, strings.NewReader(body)))
}

func TestRegistryFollowsDashboardRegisterAndRevoke(t *testing.T) {
	db, reg := testDB(t), newRegistry()
	mux := http.NewServeMux()
	registerWebHandlers(mux, db, func(string, float64) {}, reg)

	serve(mux, http.MethodPost, "/api/register-device", `{"guid":"NEW-1","type":"SENSOR","name":"Saklar"}`)
	if d, ok := reg.Get("NEW-1"); !ok || d.Name != "Saklar" {
		t.Fatalf("registered device missing from registry: %v %+v", ok, d)
	}

	serve(mux, http.MethodPost, "/api/revoke-device/NEW-1", "")
	if _, ok := reg.Get("NEW-1"); ok {
		t.Fatal("revoked device still in registry")
	}
}

func TestRegistryFollowsHiotoRegister(t *testing.T) {
	db, reg := testDB(t), newRegistry()
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { hiotoRegisterDevice(rw, r, db, reg) })

	serve(h, http.MethodPost, "/api/device", `{"guid":"NEW-2"}`)

	if _, ok := reg.Get("NEW-2"); !ok {
		t.Fatal("registered device missing from registry")
	}
}

func TestRegistryConcurrentRefresh(t *testing.T) {
	db, reg := testDB(t), newRegistry()
	if err := db.upsertDevice(Device{GUID: "A", Type: "SENSOR", Name: "a"}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				reg.Refresh(db, "A")
				reg.Get("A")
				reg.Name("A")
			}
		}()
	}
	wg.Wait()

	if reg.Name("A") != "a" || reg.Name("missing") != "" {
		t.Fatalf("unexpected names %q %q", reg.Name("A"), reg.Name("missing"))
	}
}
