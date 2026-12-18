package postgres

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/makxtr/rooms/backend/internal/session"
	"github.com/makxtr/rooms/backend/internal/session/usecase"
)

var _ usecase.Storage = (*Storage)(nil)

var now = time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

func newTestStorage(t *testing.T) *Storage {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	return New(pool)
}

func newSession(t *testing.T, s *Storage, nickname string, now time.Time) *session.Session {
	t.Helper()

	sess, _, err := session.New(nickname, now)
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	t.Cleanup(func() {
		_, err := s.pool.Exec(context.Background(), "DELETE FROM sessions WHERE id = $1", sess.ID())
		if err != nil {
			t.Errorf("delete session: %v", err)
		}
	})

	return sess
}

func TestCreateGet(t *testing.T) {
	s := newTestStorage(t)
	created := time.Date(2026, 12, 15, 10, 0, 0, 123456000, time.UTC)
	sess := newSession(t, s, "макс 🙂", created)

	if err := s.Create(t.Context(), sess); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := s.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if *got != *sess {
		t.Errorf("got %+v, want %+v", *got, *sess)
	}
}

func TestCreateDuplicate(t *testing.T) {
	s := newTestStorage(t)
	sess := newSession(t, s, "maks", now)

	if err := s.Create(t.Context(), sess); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.Create(t.Context(), sess); err == nil {
		t.Error("second create: err = nil, want an error")
	}
}

func TestCreateSameNickname(t *testing.T) {
	s := newTestStorage(t)
	first := newSession(t, s, "guest", now)
	second := newSession(t, s, "guest", now)

	if err := s.Create(t.Context(), first); err != nil {
		t.Fatalf("create first: %v", err)
	}
	if err := s.Create(t.Context(), second); err != nil {
		t.Errorf("create second: err = %v, want nil: nicknames are not unique", err)
	}
}

func TestCreateDuplicateTokenHash(t *testing.T) {
	s := newTestStorage(t)
	sess := newSession(t, s, "maks", now)
	other := newSession(t, s, "other", now)
	clash := session.Restore(other.ID(), "other", sess.TokenHash(), now)

	if err := s.Create(t.Context(), sess); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.Create(t.Context(), clash); err == nil {
		t.Error("create with a taken token hash: err = nil, want an error")
	}
}

func TestGetByTokenHash(t *testing.T) {
	s := newTestStorage(t)
	other := newSession(t, s, "other", now)
	sess := newSession(t, s, "maks", now)

	for _, v := range []*session.Session{other, sess} {
		if err := s.Create(t.Context(), v); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	got, err := s.GetByTokenHash(t.Context(), sess.TokenHash())
	if err != nil {
		t.Fatalf("get by token hash: %v", err)
	}
	if *got != *sess {
		t.Errorf("got %+v, want %+v", *got, *sess)
	}
}

func TestGetByTokenHashNotFound(t *testing.T) {
	s := newTestStorage(t)

	_, err := s.GetByTokenHash(t.Context(), "missing")
	if !errors.Is(err, session.ErrNotFound) {
		t.Errorf("err = %v, want %v", err, session.ErrNotFound)
	}
}

func TestGetNotFound(t *testing.T) {
	s := newTestStorage(t)

	_, err := s.Get(t.Context(), "missing")
	if !errors.Is(err, session.ErrNotFound) {
		t.Errorf("err = %v, want %v", err, session.ErrNotFound)
	}
}

func TestUpdate(t *testing.T) {
	s := newTestStorage(t)
	sess := newSession(t, s, "maks", now)

	if err := s.Create(t.Context(), sess); err != nil {
		t.Fatalf("create: %v", err)
	}

	updated, err := s.Update(t.Context(), sess.ID(), func(sess *session.Session) error {
		return sess.Rename("makxtr")
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Nickname() != "makxtr" || !updated.CreatedAt().Equal(now) {
		t.Errorf("returned %+v, want nickname makxtr created at %v", *updated, now)
	}

	got, err := s.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if *got != *updated {
		t.Errorf("stored %+v, want %+v", *got, *updated)
	}
}

func TestUpdateNotFound(t *testing.T) {
	s := newTestStorage(t)
	called := false

	_, err := s.Update(t.Context(), "missing", func(*session.Session) error {
		called = true
		return nil
	})
	if !errors.Is(err, session.ErrNotFound) {
		t.Errorf("err = %v, want %v", err, session.ErrNotFound)
	}
	if called {
		t.Error("fn was called for a missing session")
	}
}

func TestUpdateFnError(t *testing.T) {
	s := newTestStorage(t)
	sess := newSession(t, s, "maks", now)
	errFn := errors.New("changed my mind")

	if err := s.Create(t.Context(), sess); err != nil {
		t.Fatalf("create: %v", err)
	}

	_, err := s.Update(t.Context(), sess.ID(), func(sess *session.Session) error {
		if err := sess.Rename("makxtr"); err != nil {
			return err
		}
		return errFn
	})
	if !errors.Is(err, errFn) {
		t.Fatalf("err = %v, want %v", err, errFn)
	}

	got, err := s.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Nickname() != "maks" {
		t.Errorf("nickname = %q, want %q: a rejected change was saved", got.Nickname(), "maks")
	}
}

func TestUpdateWaitsForRunningUpdate(t *testing.T) {
	s := newTestStorage(t)
	sess := newSession(t, s, "maks", now)

	if err := s.Create(t.Context(), sess); err != nil {
		t.Fatalf("create: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	first := make(chan error, 1)
	second := make(chan error, 1)
	seenBySecond := ""

	go func() {
		_, err := s.Update(t.Context(), sess.ID(), func(sess *session.Session) error {
			close(started)
			<-release
			return sess.Rename("first")
		})
		first <- err
	}()
	<-started

	go func() {
		_, err := s.Update(t.Context(), sess.ID(), func(sess *session.Session) error {
			seenBySecond = sess.Nickname()
			return sess.Rename("second")
		})
		second <- err
	}()

	select {
	case err := <-second:
		close(release)
		<-first
		t.Fatalf("second update finished while the first was running, err = %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)

	if err := <-first; err != nil {
		t.Errorf("first update: err = %v, want nil", err)
	}
	if err := <-second; err != nil {
		t.Errorf("second update: err = %v, want nil", err)
	}
	if seenBySecond != "first" {
		t.Errorf("second update saw nickname %q, want %q", seenBySecond, "first")
	}
}
