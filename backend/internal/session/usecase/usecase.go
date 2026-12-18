package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/makxtr/rooms/backend/internal/session"
)

type Storage interface {
	Create(ctx context.Context, s *session.Session) error
	Get(ctx context.Context, id string) (*session.Session, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*session.Session, error)
	Update(ctx context.Context, id string, fn func(*session.Session) error) (*session.Session, error)
}

type Service struct {
	storage Storage
	now     func() time.Time
}

func New(storage Storage, now func() time.Time) *Service {
	return &Service{storage: storage, now: now}
}

func (s *Service) Create(ctx context.Context, nickname string) (*session.Session, string, error) {
	sess, token, err := session.New(nickname, s.now())
	if err != nil {
		return nil, "", err
	}

	if err := s.storage.Create(ctx, sess); err != nil {
		return nil, "", fmt.Errorf("create session: %w", err)
	}

	return sess, token, nil
}

func (s *Service) Get(ctx context.Context, id string) (*session.Session, error) {
	sess, err := s.storage.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}

	return sess, nil
}

func (s *Service) GetByToken(ctx context.Context, token string) (*session.Session, error) {
	sess, err := s.storage.GetByTokenHash(ctx, session.HashToken(token))
	if err != nil {
		return nil, fmt.Errorf("get session by token: %w", err)
	}

	return sess, nil
}

func (s *Service) Rename(ctx context.Context, id, nickname string) (*session.Session, error) {
	sess, err := s.storage.Update(ctx, id, func(sess *session.Session) error {
		return sess.Rename(nickname)
	})
	if err != nil {
		return nil, fmt.Errorf("update session: %w", err)
	}

	return sess, nil
}
