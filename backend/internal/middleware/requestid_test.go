package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serveRequestID(t *testing.T, header string) (inCtx, inResponse string) {
	t.Helper()

	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		inCtx = RequestIDFrom(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/rooms/abc", nil)
	if header != "" {
		req.Header.Set(requestIDHeader, header)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return inCtx, rec.Header().Get(requestIDHeader)
}

func TestRequestIDGenerated(t *testing.T) {
	first, inResponse := serveRequestID(t, "")

	if first == "" {
		t.Fatal("request id in context is empty")
	}
	if inResponse != first {
		t.Errorf("response header = %q, want %q", inResponse, first)
	}

	second, _ := serveRequestID(t, "")
	if second == first {
		t.Errorf("two requests got the same id %q", first)
	}
}

func TestRequestIDIncoming(t *testing.T) {
	tests := []struct {
		name   string
		header string
		keep   bool
	}{
		{name: "valid", header: "abc-DEF_123", keep: true},
		{name: "max length", header: strings.Repeat("a", maxRequestIDLen), keep: true},
		{name: "too long", header: strings.Repeat("a", maxRequestIDLen+1)},
		{name: "space", header: "abc def"},
		{name: "quote", header: `abc"def`},
		{name: "non ASCII", header: "абв"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inCtx, inResponse := serveRequestID(t, tt.header)

			if inCtx == "" {
				t.Fatal("request id in context is empty")
			}
			if inResponse != inCtx {
				t.Errorf("response header = %q, want %q", inResponse, inCtx)
			}
			if kept := inCtx == tt.header; kept != tt.keep {
				t.Errorf("id = %q for header %q, kept = %v, want %v", inCtx, tt.header, kept, tt.keep)
			}
		})
	}
}

func TestRequestIDFromEmptyContext(t *testing.T) {
	if id := RequestIDFrom(t.Context()); id != "" {
		t.Errorf("id = %q, want empty", id)
	}
}
