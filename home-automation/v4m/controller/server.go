package main

import (
	"net/http"
	"time"
)

const maxBodyBytes = 10 << 20

// newServer bounds slow and oversized requests. There is no write timeout:
// WebSocket and SSE connections stay open.
func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           http.MaxBytesHandler(h, maxBodyBytes),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}
