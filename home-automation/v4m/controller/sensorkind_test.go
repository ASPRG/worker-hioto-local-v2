package main

import (
	"net/http"
	"testing"
)

func TestSensorEndpointRefusesActuators(t *testing.T) {
	db, reg := testDB(t), newRegistry()
	var published []string
	mux := http.NewServeMux()
	registerWebHandlers(mux, db, func(guid string, _ float64) { published = append(published, guid) }, reg)

	serve(mux, http.MethodPost, "/api/register-device", `{"guid":"ACT-1","type":"AKTUATOR","category":"AKTUATOR"}`)
	code := codeOf(mux, http.MethodPost, "/api/sensor", `{"serial":"ACT-1","value":1}`)

	if code != http.StatusBadRequest || len(published) != 0 {
		t.Fatalf("status %d, published %v", code, published)
	}
}
