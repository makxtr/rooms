package usecase

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/makxtr/rooms/backend/internal/room"
)

const randomSlugLen = 12

type Storage interface {
	Create(ctx context.Context, r *room.Room) error
	Get(ctx context.Context, slug string) (*room.Room, error)
	Update(ctx context.Context, slug string, fn func(*room.Room) error) (*room.Room, error)
}

type Service struct {
	storage Storage
	now     func() time.Time
}

func New(storage Storage, now func() time.Time) *Service {
	return &Service{storage: storage, now: now}
}

func (s *Service) Create(ctx context.Context, creatorID, slug string) (*room.Room, error) {
	if slug == "" {
		slug = randomSlug()
	}

	r, err := room.New(slug, creatorID, s.now())
	if err != nil {
		return nil, err
	}

	if err := s.storage.Create(ctx, r); err != nil {
		return nil, fmt.Errorf("create room: %w", err)
	}

	return r, nil
}

func (s *Service) Get(ctx context.Context, slug string) (*room.Room, error) {
	slug, err := room.CleanSlug(slug)
	if err != nil {
		return nil, err
	}

	r, err := s.storage.Get(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("get room: %w", err)
	}

	return r, nil
}

func (s *Service) ChangeTopic(ctx context.Context, slug, actorID, topic string) (*room.Room, error) {
	slug, err := room.CleanSlug(slug)
	if err != nil {
		return nil, err
	}

	r, err := s.storage.Update(ctx, slug, func(r *room.Room) error {
		return r.ChangeTopic(actorID, topic)
	})
	if err != nil {
		return nil, fmt.Errorf("update room: %w", err)
	}

	return r, nil
}

func randomSlug() string {
	return strings.ToLower(rand.Text())[:randomSlugLen]
}
