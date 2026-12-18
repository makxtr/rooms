package memory

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/makxtr/rooms/backend/internal/session"
	"github.com/makxtr/rooms/backend/internal/session/usecase"
)

var _ usecase.Storage = (*Storage)(nil)

var now = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

func TestCreateGet(t *testing.T) {
	st := New()
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)

	got, err := st.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got.ID() != sess.ID() {
		t.Errorf("ID() = %q, want %q", got.ID(), sess.ID())
	}
	if got.Nickname() != sess.Nickname() {
		t.Errorf("Nickname() = %q, want %q", got.Nickname(), sess.Nickname())
	}
	if !got.CreatedAt().Equal(sess.CreatedAt()) {
		t.Errorf("CreatedAt() = %v, want %v", got.CreatedAt(), sess.CreatedAt())
	}
}

func TestGetNotFound(t *testing.T) {
	st := New()

	got, err := st.Get(t.Context(), "missing")
	if !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("Get() error = %v, want %v", err, session.ErrNotFound)
	}
	if got != nil {
		t.Errorf("Get() = %+v, want nil", got)
	}
}

func TestGetByTokenHash(t *testing.T) {
	st := New()
	mustCreate(t, st, mustNew(t, "other"))
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)

	got, err := st.GetByTokenHash(t.Context(), sess.TokenHash())
	if err != nil {
		t.Fatalf("GetByTokenHash() error = %v", err)
	}
	if got.ID() != sess.ID() {
		t.Errorf("ID() = %q, want %q", got.ID(), sess.ID())
	}
}

func TestGetByTokenHashNotFound(t *testing.T) {
	st := New()
	mustCreate(t, st, mustNew(t, "maks"))

	_, err := st.GetByTokenHash(t.Context(), "missing")
	if !errors.Is(err, session.ErrNotFound) {
		t.Errorf("GetByTokenHash() error = %v, want %v", err, session.ErrNotFound)
	}
}

func TestCreateKeepsOwnCopy(t *testing.T) {
	st := New()
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)

	if err := sess.Rename("other"); err != nil {
		t.Fatalf("Rename() error = %v", err)
	}

	got, err := st.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Nickname() != "maks" {
		t.Errorf("Nickname() = %q, want %q: a change without Update leaked into storage", got.Nickname(), "maks")
	}
}

func TestGetReturnsCopy(t *testing.T) {
	st := New()
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)

	first, err := st.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if err := first.Rename("other"); err != nil {
		t.Fatalf("Rename() error = %v", err)
	}

	second, err := st.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if second.Nickname() != "maks" {
		t.Errorf("Nickname() = %q, want %q: a change without Update leaked into storage", second.Nickname(), "maks")
	}
}

func TestCreateDuplicate(t *testing.T) {
	st := New()
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)

	if err := st.Create(t.Context(), sess); err == nil {
		t.Error("second Create() error = nil, want an error")
	}
}

func TestUpdate(t *testing.T) {
	st := New()
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)

	updated, err := st.Update(t.Context(), sess.ID(), func(s *session.Session) error {
		return s.Rename("other")
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Nickname() != "other" {
		t.Errorf("returned Nickname() = %q, want %q", updated.Nickname(), "other")
	}

	got, err := st.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Nickname() != "other" {
		t.Errorf("stored Nickname() = %q, want %q", got.Nickname(), "other")
	}
}

func TestUpdateNotFound(t *testing.T) {
	st := New()
	called := false

	_, err := st.Update(t.Context(), "missing", func(*session.Session) error {
		called = true
		return nil
	})
	if !errors.Is(err, session.ErrNotFound) {
		t.Errorf("Update() error = %v, want %v", err, session.ErrNotFound)
	}
	if called {
		t.Error("fn was called for a missing session")
	}
}

func TestUpdateFnError(t *testing.T) {
	st := New()
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)
	errFn := errors.New("changed my mind")

	_, err := st.Update(t.Context(), sess.ID(), func(s *session.Session) error {
		if err := s.Rename("other"); err != nil {
			return err
		}
		return errFn
	})
	if !errors.Is(err, errFn) {
		t.Fatalf("Update() error = %v, want %v", err, errFn)
	}

	got, err := st.Get(t.Context(), sess.ID())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Nickname() != "maks" {
		t.Errorf("Nickname() = %q, want %q: a rejected change leaked into storage", got.Nickname(), "maks")
	}
}

func TestUpdateWaitsForRunningUpdate(t *testing.T) {
	st := New()
	sess := mustNew(t, "maks")
	mustCreate(t, st, sess)

	started := make(chan struct{})
	release := make(chan struct{})
	first := make(chan error, 1)
	second := make(chan error, 1)
	var seenBySecond string

	go func() {
		_, err := st.Update(t.Context(), sess.ID(), func(s *session.Session) error {
			close(started)
			<-release
			return s.Rename("first")
		})
		first <- err
	}()
	<-started

	go func() {
		_, err := st.Update(t.Context(), sess.ID(), func(s *session.Session) error {
			seenBySecond = s.Nickname()
			return s.Rename("second")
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
		t.Errorf("second update saw nickname %q, want %q: it did not wait for the first", seenBySecond, "first")
	}
}

func TestConcurrentAccess(t *testing.T) {
	st := New()
	ctx := t.Context()

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			sess, _, err := session.New(fmt.Sprintf("user %d", i), now)
			if err != nil {
				t.Errorf("New() error = %v", err)
				return
			}
			if err := st.Create(ctx, sess); err != nil {
				t.Errorf("Create() error = %v", err)
				return
			}
			if _, err := st.Get(ctx, sess.ID()); err != nil {
				t.Errorf("Get() error = %v", err)
			}
		})
	}
	wg.Wait()
}

func mustNew(t *testing.T, nickname string) *session.Session {
	t.Helper()

	sess, _, err := session.New(nickname, now)
	if err != nil {
		t.Fatalf("New(%q) error = %v", nickname, err)
	}

	return sess
}

func mustCreate(t *testing.T, st *Storage, sess *session.Session) {
	t.Helper()

	if err := st.Create(t.Context(), sess); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}
