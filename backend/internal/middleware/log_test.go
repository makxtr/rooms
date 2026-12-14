package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func serve(t *testing.T, h http.HandlerFunc, method, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	rec := httptest.NewRecorder()
	Log(log)(h).ServeHTTP(rec, httptest.NewRequest(method, path, nil))

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log is not one JSON record: %v, log %q", err, buf.String())
	}

	return rec, entry
}

func TestLog(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus float64
		wantBytes  float64
	}{
		{
			name: "explicit status",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte("nope"))
			},
			wantStatus: 404,
			wantBytes:  4,
		},
		{
			name: "write without status",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("hello"))
				_, _ = w.Write([]byte(" world"))
			},
			wantStatus: 200,
			wantBytes:  11,
		},
		{
			name:       "nothing written",
			handler:    func(http.ResponseWriter, *http.Request) {},
			wantStatus: 200,
			wantBytes:  0,
		},
		{
			name: "first status wins",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusConflict)
				w.WriteHeader(http.StatusOK)
			},
			wantStatus: 409,
			wantBytes:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, entry := serve(t, tt.handler, http.MethodPatch, "/rooms/abc")

			if entry["msg"] != "request" {
				t.Errorf("msg = %v, want %q", entry["msg"], "request")
			}
			if entry["method"] != "PATCH" {
				t.Errorf("method = %v, want %q", entry["method"], "PATCH")
			}
			if entry["path"] != "/rooms/abc" {
				t.Errorf("path = %v, want %q", entry["path"], "/rooms/abc")
			}
			if entry["status"] != tt.wantStatus {
				t.Errorf("status = %v, want %v", entry["status"], tt.wantStatus)
			}
			if entry["bytes"] != tt.wantBytes {
				t.Errorf("bytes = %v, want %v", entry["bytes"], tt.wantBytes)
			}

			d, ok := entry["duration"].(string)
			if !ok {
				t.Fatalf("duration = %v, want a string", entry["duration"])
			}
			if _, err := time.ParseDuration(d); err != nil {
				t.Errorf("duration %q is not a duration: %v", d, err)
			}
		})
	}
}

func TestLogKeepsResponse(t *testing.T) {
	h := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}

	rec, _ := serve(t, h, http.MethodPost, "/rooms")

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}
	if rec.Body.String() != `{"ok":true}` {
		t.Errorf("body = %q, want %q", rec.Body.String(), `{"ok":true}`)
	}
}

func TestRecorderUnwrap(t *testing.T) {
	h := func(w http.ResponseWriter, _ *http.Request) {
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("Flush() through the wrapper error = %v", err)
		}
	}

	rec, _ := serve(t, h, http.MethodGet, "/stream")

	if !rec.Flushed {
		t.Error("Flush() did not reach the underlying ResponseWriter")
	}
}
