package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/makxtr/rooms/backend/internal/session"
)

type Storage struct {
	mu       sync.Mutex
	sessions map[string]session.Session
}

func New() *Storage {
	return &Storage{
		sessions: make(map[string]session.Session),
	}
}

func (s *Storage) Create(_ context.Context, sess *session.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[sess.ID()]; ok {
		return fmt.Errorf("session %s already exists", sess.ID())
	}
	s.sessions[sess.ID()] = *sess

	return nil
}

func (s *Storage) Get(_ context.Context, id string) (*session.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[id]
	if !ok {
		return nil, session.ErrNotFound
	}

	return &sess, nil
}

func (s *Storage) GetByTokenHash(_ context.Context, tokenHash string) (*session.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.sessions {
		if sess.TokenHash() == tokenHash {
			return &sess, nil
		}
	}

	return nil, session.ErrNotFound
}

func (s *Storage) Update(_ context.Context, id string, fn func(*session.Session) error) (*session.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[id]
	if !ok {
		return nil, session.ErrNotFound
	}

	if err := fn(&sess); err != nil {
		return nil, err
	}
	s.sessions[id] = sess

	return &sess, nil
}
