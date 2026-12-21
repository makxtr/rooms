package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/makxtr/rooms/backend/internal/session"
)

const (
	knownToken = "token-1"
	knownID    = "id-1"
)

var now = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

type fakeService struct {
	err          error
	gotNicknames []string
	gotTokens    []string
	gotIDs       []string
}

func (f *fakeService) Create(_ context.Context, nickname string) (*session.Session, string, error) {
	f.gotNicknames = append(f.gotNicknames, nickname)
	if f.err != nil {
		return nil, "", f.err
	}

	return restore(nickname), knownToken, nil
}

func (f *fakeService) GetByToken(_ context.Context, token string) (*session.Session, error) {
	f.gotTokens = append(f.gotTokens, token)
	if token != knownToken {
		return nil, session.ErrNotFound
	}

	return restore("maks"), nil
}

func (f *fakeService) Rename(_ context.Context, id, nickname string) (*session.Session, error) {
	f.gotIDs = append(f.gotIDs, id)
	f.gotNicknames = append(f.gotNicknames, nickname)
	if f.err != nil {
		return nil, f.err
	}

	return restore(nickname), nil
}

func restore(nickname string) *session.Session {
	return session.Restore(knownID, nickname, session.HashToken(knownToken), now)
}

type request struct {
	method string
	path   string
	body   string
	token  string
	secure bool
}

func do(t *testing.T, svc Service, req request) *httptest.ResponseRecorder {
	t.Helper()

	mux := http.NewServeMux()
	New(svc, slog.New(slog.DiscardHandler), req.secure).Register(mux)

	r := httptest.NewRequest(req.method, req.path, strings.NewReader(req.body))
	if req.token != "" {
		r.AddCookie(&http.Cookie{Name: cookieName, Value: req.token})
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)

	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}

	return v
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, msg string) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, status, rec.Body.String())
	}
	if got := decode[errorResponse](t, rec); got.Error != msg {
		t.Errorf("error = %q, want %q", got.Error, msg)
	}
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}

	return cookies[0]
}

func TestCreate(t *testing.T) {
	svc := &fakeService{}

	rec := do(t, svc, request{method: http.MethodPost, path: "/api/sessions", body: `{"nickname":"maks"}`})

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusCreated, rec.Body.String())
	}
	want := sessionResponse{ID: knownID, Nickname: "maks", CreatedAt: now}
	if got := decode[sessionResponse](t, rec); got != want {
		t.Errorf("body = %+v, want %+v", got, want)
	}
	if strings.Contains(rec.Body.String(), knownToken) || strings.Contains(rec.Body.String(), session.HashToken(knownToken)) {
		t.Errorf("body %q leaks the token or its hash", rec.Body.String())
	}

	c := sessionCookie(t, rec)
	if c.Name != cookieName || c.Value != knownToken {
		t.Errorf("cookie = %s=%s, want %s=%s", c.Name, c.Value, cookieName, knownToken)
	}
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 30*24*60*60 {
		t.Errorf("cookie = %+v, want HttpOnly, SameSite=Lax, Path=/, Max-Age of 30 days", c)
	}
	if c.Secure {
		t.Error("cookie is Secure, want not Secure when the handler is built with secureCookie=false")
	}
}

func TestCreateSecureCookie(t *testing.T) {
	rec := do(t, &fakeService{}, request{method: http.MethodPost, path: "/api/sessions", body: `{"nickname":"maks"}`, secure: true})

	if !sessionCookie(t, rec).Secure {
		t.Error("cookie is not Secure, want Secure when the handler is built with secureCookie=true")
	}
}

func TestCreateErrors(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		msg    string
	}{
		{name: "invalid nickname", body: `{"nickname":" "}`, err: session.ErrInvalidNickname, status: http.StatusBadRequest, msg: session.ErrInvalidNickname.Error()},
		{name: "invalid JSON", body: `{"nickname":`, status: http.StatusBadRequest, msg: "invalid JSON"},
		{name: "storage is down", body: `{"nickname":"maks"}`, err: errors.New("pool: connection refused"), status: http.StatusInternalServerError, msg: "internal error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, &fakeService{err: tt.err}, request{method: http.MethodPost, path: "/api/sessions", body: tt.body})

			wantError(t, rec, tt.status, tt.msg)
			if n := len(rec.Result().Cookies()); n != 0 {
				t.Errorf("got %d cookies on an error, want 0", n)
			}
		})
	}
}

func TestMe(t *testing.T) {
	svc := &fakeService{}

	rec := do(t, svc, request{method: http.MethodGet, path: "/api/sessions/me", token: knownToken})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body.String())
	}
	want := sessionResponse{ID: knownID, Nickname: "maks", CreatedAt: now}
	if got := decode[sessionResponse](t, rec); got != want {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestNotAuthenticated(t *testing.T) {
	requests := map[string]request{
		"me without a cookie":       {method: http.MethodGet, path: "/api/sessions/me"},
		"me with an unknown token":  {method: http.MethodGet, path: "/api/sessions/me", token: "stolen"},
		"me with the public id":     {method: http.MethodGet, path: "/api/sessions/me", token: knownID},
		"rename without a cookie":   {method: http.MethodPatch, path: "/api/sessions/me", body: `{"nickname":"x"}`},
		"rename with unknown token": {method: http.MethodPatch, path: "/api/sessions/me", body: `{"nickname":"x"}`, token: "stolen"},
	}

	for name, req := range requests {
		t.Run(name, func(t *testing.T) {
			svc := &fakeService{}

			wantError(t, do(t, svc, req), http.StatusUnauthorized, "not authenticated")
			if len(svc.gotIDs) != 0 {
				t.Errorf("Rename was called for %v without a valid session", svc.gotIDs)
			}
		})
	}
}

func TestRename(t *testing.T) {
	svc := &fakeService{}

	rec := do(t, svc, request{method: http.MethodPatch, path: "/api/sessions/me", body: `{"nickname":"Макс"}`, token: knownToken})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body.String())
	}
	want := sessionResponse{ID: knownID, Nickname: "Макс", CreatedAt: now}
	if got := decode[sessionResponse](t, rec); got != want {
		t.Errorf("body = %+v, want %+v", got, want)
	}
	if len(svc.gotIDs) != 1 || svc.gotIDs[0] != knownID {
		t.Errorf("Rename got ids %v, want only %q taken from the session found by the cookie", svc.gotIDs, knownID)
	}
}

func TestRenameIgnoresIDInBody(t *testing.T) {
	svc := &fakeService{}

	rec := do(t, svc, request{method: http.MethodPatch, path: "/api/sessions/me", body: `{"id":"victim","nickname":"x"}`, token: knownToken})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if len(svc.gotIDs) != 1 || svc.gotIDs[0] != knownID {
		t.Errorf("Rename got ids %v, want only %q: the id must never come from the request", svc.gotIDs, knownID)
	}
}

func TestRenameErrors(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		msg    string
	}{
		{name: "invalid nickname", body: `{"nickname":" "}`, err: session.ErrInvalidNickname, status: http.StatusBadRequest, msg: session.ErrInvalidNickname.Error()},
		{name: "invalid JSON", body: `nope`, status: http.StatusBadRequest, msg: "invalid JSON"},
		{name: "session gone", body: `{"nickname":"x"}`, err: session.ErrNotFound, status: http.StatusUnauthorized, msg: "not authenticated"},
		{name: "storage is down", body: `{"nickname":"x"}`, err: errors.New("pool: connection refused"), status: http.StatusInternalServerError, msg: "internal error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, &fakeService{err: tt.err}, request{method: http.MethodPatch, path: "/api/sessions/me", body: tt.body, token: knownToken})

			wantError(t, rec, tt.status, tt.msg)
		})
	}
}
