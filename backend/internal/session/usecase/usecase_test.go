package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/makxtr/rooms/backend/internal/session"
)

var (
	now        = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	errStorage = errors.New("storage is down")
)

type fakeStorage struct {
	sessions map[string]session.Session
	saves    int
	saveErr  error
}

func (f *fakeStorage) Create(_ context.Context, s *session.Session) error {
	if f.saveErr != nil {
		return f.saveErr
	}

	f.sessions[s.ID()] = *s
	f.saves++

	return nil
}

func (f *fakeStorage) Get(_ context.Context, id string) (*session.Session, error) {
	s, ok := f.sessions[id]
	if !ok {
		return nil, session.ErrNotFound
	}

	return &s, nil
}

func (f *fakeStorage) GetByTokenHash(_ context.Context, tokenHash string) (*session.Session, error) {
	for _, s := range f.sessions {
		if s.TokenHash() == tokenHash {
			return &s, nil
		}
	}

	return nil, session.ErrNotFound
}

func (f *fakeStorage) Update(_ context.Context, id string, fn func(*session.Session) error) (*session.Session, error) {
	s, ok := f.sessions[id]
	if !ok {
		return nil, session.ErrNotFound
	}

	if err := fn(&s); err != nil {
		return nil, err
	}
	if f.saveErr != nil {
		return nil, f.saveErr
	}

	f.sessions[id] = s
	f.saves++

	return &s, nil
}

func newService() (*Service, *fakeStorage) {
	st := &fakeStorage{sessions: map[string]session.Session{}}

	return New(st, func() time.Time { return now }), st
}

func TestCreate(t *testing.T) {
	svc, st := newService()

	got, token, err := svc.Create(t.Context(), " maks ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.Nickname() != "maks" {
		t.Errorf("Nickname() = %q, want %q", got.Nickname(), "maks")
	}
	if !got.CreatedAt().Equal(now) {
		t.Errorf("CreatedAt() = %v, want %v", got.CreatedAt(), now)
	}

	stored, ok := st.sessions[got.ID()]
	if !ok {
		t.Fatal("session is not in storage")
	}
	if stored.Nickname() != "maks" {
		t.Errorf("stored Nickname() = %q, want %q", stored.Nickname(), "maks")
	}
	if token == "" || stored.TokenHash() != session.HashToken(token) {
		t.Errorf("stored TokenHash() = %q, want the hash of the returned token %q", stored.TokenHash(), token)
	}
}

func TestCreateInvalidNickname(t *testing.T) {
	svc, st := newService()

	_, _, err := svc.Create(t.Context(), "  ")
	if !errors.Is(err, session.ErrInvalidNickname) {
		t.Fatalf("Create() error = %v, want %v", err, session.ErrInvalidNickname)
	}
	if st.saves != 0 {
		t.Errorf("saves = %d, want 0", st.saves)
	}
}

func TestCreateStorageError(t *testing.T) {
	svc, st := newService()
	st.saveErr = errStorage

	_, _, err := svc.Create(t.Context(), "maks")
	if !errors.Is(err, errStorage) {
		t.Fatalf("Create() error = %v, want %v", err, errStorage)
	}
}

func TestGet(t *testing.T) {
	svc, _ := newService()
	created := mustCreate(t, svc, "maks")

	got, err := svc.Get(t.Context(), created.ID())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID() != created.ID() || got.Nickname() != "maks" {
		t.Errorf("Get() = %+v, want session %q", got, created.ID())
	}
}

func TestGetByToken(t *testing.T) {
	svc, _ := newService()
	mustCreate(t, svc, "other")
	created, token, err := svc.Create(t.Context(), "maks")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := svc.GetByToken(t.Context(), token)
	if err != nil {
		t.Fatalf("GetByToken() error = %v", err)
	}
	if got.ID() != created.ID() {
		t.Errorf("GetByToken() = session %q, want %q", got.ID(), created.ID())
	}
}

func TestGetByTokenRejectsIDAndHash(t *testing.T) {
	svc, _ := newService()
	created := mustCreate(t, svc, "maks")

	for name, value := range map[string]string{"id": created.ID(), "hash": created.TokenHash(), "empty": ""} {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.GetByToken(t.Context(), value); !errors.Is(err, session.ErrNotFound) {
				t.Errorf("GetByToken() error = %v, want %v", err, session.ErrNotFound)
			}
		})
	}
}

func TestNotFound(t *testing.T) {
	svc, _ := newService()
	ctx := t.Context()

	calls := map[string]func() error{
		"Get":        func() error { _, err := svc.Get(ctx, "missing"); return err },
		"GetByToken": func() error { _, err := svc.GetByToken(ctx, "missing"); return err },
		"Rename":     func() error { _, err := svc.Rename(ctx, "missing", "x"); return err },
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); !errors.Is(err, session.ErrNotFound) {
				t.Errorf("error = %v, want %v", err, session.ErrNotFound)
			}
		})
	}
}

func TestRename(t *testing.T) {
	svc, st := newService()
	created := mustCreate(t, svc, "maks")

	got, err := svc.Rename(t.Context(), created.ID(), "Макс")
	if err != nil {
		t.Fatalf("Rename() error = %v", err)
	}
	if got.Nickname() != "Макс" {
		t.Errorf("Nickname() = %q, want %q", got.Nickname(), "Макс")
	}

	stored := st.sessions[created.ID()]
	if stored.Nickname() != "Макс" {
		t.Errorf("stored Nickname() = %q, want %q", stored.Nickname(), "Макс")
	}
}

func TestRenameInvalidNickname(t *testing.T) {
	svc, st := newService()
	created := mustCreate(t, svc, "maks")
	saves := st.saves

	_, err := svc.Rename(t.Context(), created.ID(), " ")
	if !errors.Is(err, session.ErrInvalidNickname) {
		t.Fatalf("Rename() error = %v, want %v", err, session.ErrInvalidNickname)
	}
	if st.saves != saves {
		t.Errorf("saves = %d, want %d: a rejected change must not be saved", st.saves, saves)
	}

	stored := st.sessions[created.ID()]
	if stored.Nickname() != "maks" {
		t.Errorf("stored Nickname() = %q, want %q", stored.Nickname(), "maks")
	}
}

func TestRenameStorageError(t *testing.T) {
	svc, st := newService()
	created := mustCreate(t, svc, "maks")
	st.saveErr = errStorage

	if _, err := svc.Rename(t.Context(), created.ID(), "Макс"); !errors.Is(err, errStorage) {
		t.Errorf("Rename() error = %v, want %v", err, errStorage)
	}
}

func mustCreate(t *testing.T, svc *Service, nickname string) *session.Session {
	t.Helper()

	created, _, err := svc.Create(t.Context(), nickname)
	if err != nil {
		t.Fatalf("Create(%q) error = %v", nickname, err)
	}

	return created
}
