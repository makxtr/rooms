package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/makxtr/rooms/backend/internal/config"
	"github.com/makxtr/rooms/backend/internal/middleware"
)

func TestNewLoggerJSON(t *testing.T) {
	var buf bytes.Buffer
	log := newLogger(&buf, config.Log{LogLevel: slog.LevelInfo, LogFormat: config.FormatJSON})

	log.Info("hello", "key", "value")

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, buf.String())
	}
	if rec["msg"] != "hello" || rec["key"] != "value" {
		t.Errorf("unexpected record: %v", rec)
	}
}

func TestNewLoggerText(t *testing.T) {
	var buf bytes.Buffer
	log := newLogger(&buf, config.Log{LogLevel: slog.LevelInfo, LogFormat: config.FormatText})

	log.Info("hello", "key", "value")

	if got := buf.String(); !strings.Contains(got, "msg=hello") || !strings.Contains(got, "key=value") {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestNewLoggerLevel(t *testing.T) {
	var buf bytes.Buffer
	log := newLogger(&buf, config.Log{LogLevel: slog.LevelWarn, LogFormat: config.FormatText})

	log.Info("hidden")
	if buf.Len() != 0 {
		t.Errorf("info record written at warn level: %s", buf.String())
	}

	log.Warn("shown")
	if !strings.Contains(buf.String(), "shown") {
		t.Errorf("warn record missing: %s", buf.String())
	}
}

func requestContext(t *testing.T) (context.Context, string) {
	t.Helper()

	var ctx context.Context
	h := middleware.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		ctx = r.Context()
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	return ctx, middleware.RequestIDFrom(ctx)
}

func TestLoggerRequestID(t *testing.T) {
	ctx, id := requestContext(t)

	tests := []struct {
		name   string
		derive func(*slog.Logger) *slog.Logger
	}{
		{name: "plain", derive: func(l *slog.Logger) *slog.Logger { return l }},
		{name: "after With", derive: func(l *slog.Logger) *slog.Logger { return l.With("component", "rooms") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			log := tt.derive(newLogger(&buf, config.Log{LogLevel: slog.LevelInfo, LogFormat: config.FormatJSON}))

			log.InfoContext(ctx, "hello")

			var rec map[string]any
			if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
				t.Fatalf("output is not JSON: %v\n%s", err, buf.String())
			}
			if rec["request_id"] != id {
				t.Errorf("request_id = %v, want %q", rec["request_id"], id)
			}
		})
	}
}

func TestLoggerRequestIDAfterWithGroup(t *testing.T) {
	ctx, id := requestContext(t)

	var buf bytes.Buffer
	log := newLogger(&buf, config.Log{LogLevel: slog.LevelInfo, LogFormat: config.FormatText}).WithGroup("rooms")

	log.InfoContext(ctx, "hello")

	if !strings.Contains(buf.String(), "request_id="+id) {
		t.Errorf("request_id missing after WithGroup: %s", buf.String())
	}
}

func TestLoggerNoRequestID(t *testing.T) {
	var buf bytes.Buffer
	log := newLogger(&buf, config.Log{LogLevel: slog.LevelInfo, LogFormat: config.FormatJSON})

	log.Info("hello")
	log.InfoContext(t.Context(), "hello")

	if strings.Contains(buf.String(), "request_id") {
		t.Errorf("request_id written without a request: %s", buf.String())
	}
}
