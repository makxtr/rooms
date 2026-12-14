package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func serveReady(ping func(context.Context) error, timeout time.Duration) (*httptest.ResponseRecorder, string) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))

	rec := httptest.NewRecorder()
	readyHandler(log, ping, timeout).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))

	return rec, buf.String()
}

func TestReady(t *testing.T) {
	rec, logged := serveReady(func(context.Context) error { return nil }, time.Second)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "OK" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "OK")
	}
	if logged != "" {
		t.Errorf("log = %q, want empty", logged)
	}
}

func TestReadyPingFails(t *testing.T) {
	rec, logged := serveReady(func(context.Context) error {
		return errors.New("dial tcp 10.0.0.5:5432: connection refused")
	}, time.Second)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if strings.Contains(rec.Body.String(), "10.0.0.5") {
		t.Errorf("body leaks the error: %q", rec.Body.String())
	}
	if !strings.Contains(logged, "level=WARN") || !strings.Contains(logged, "10.0.0.5") {
		t.Errorf("log = %q, want a WARN record with the error", logged)
	}
}

func TestReadyTimeout(t *testing.T) {
	start := time.Now()
	rec, _ := serveReady(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}, 10*time.Millisecond)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("handler took %v, want about 10ms", elapsed)
	}
}
