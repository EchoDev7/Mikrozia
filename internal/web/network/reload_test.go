package network

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestReloadHTTPRebindsCleanly(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go ServeHTTP(srv, ln, "test server")
	defer func() {
		_ = srv.Close()
		_ = ln.Close()
	}()

	if err := ReloadHTTP(&srv, &ln, mux, nil, "", ""); err != nil {
		t.Fatalf("ReloadHTTP failed: %v", err)
	}

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + addr + "/ping")
	if err != nil {
		t.Fatalf("GET after ReloadHTTP failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}
