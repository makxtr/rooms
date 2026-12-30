package room

import (
	"errors"
	"time"

	"github.com/makxtr/rooms/backend/internal/text"
)

const (
	minSlugLen  = 3
	maxSlugLen  = 32
	maxTopicLen = 100
)

var (
	ErrInvalidSlug  = errors.New("slug must be 3 to 32 characters: latin letters, digits, hyphen or underscore")
	ErrInvalidTopic = errors.New("topic must be 1 to 100 characters without control or invisible characters")
	ErrForbidden    = errors.New("only the room creator can do this")
	ErrEmptyCreator = errors.New("room creator must not be empty")
	ErrNotFound     = errors.New("room not found")
	ErrSlugTaken    = errors.New("room slug is already taken")
)

type Room struct {
	slug      string
	topic     string
	creatorID string
	createdAt time.Time
}

func New(slug, creatorID string, now time.Time) (*Room, error) {
	if creatorID == "" {
		return nil, ErrEmptyCreator
	}

	slug, err := CleanSlug(slug)
	if err != nil {
		return nil, err
	}

	return &Room{
		slug:      slug,
		topic:     "#" + slug,
		creatorID: creatorID,
		createdAt: now,
	}, nil
}

func Restore(slug, topic, creatorID string, createdAt time.Time) *Room {
	return &Room{
		slug:      slug,
		topic:     topic,
		creatorID: creatorID,
		createdAt: createdAt,
	}
}

func (r *Room) ChangeTopic(actorID, topic string) error {
	if actorID == "" || actorID != r.creatorID {
		return ErrForbidden
	}

	topic, err := cleanTopic(topic)
	if err != nil {
		return err
	}

	r.topic = topic

	return nil
}

func (r *Room) Slug() string         { return r.slug }
func (r *Room) Topic() string        { return r.topic }
func (r *Room) CreatorID() string    { return r.creatorID }
func (r *Room) CreatedAt() time.Time { return r.createdAt }

func CleanSlug(slug string) (string, error) {
	if len(slug) < minSlugLen || len(slug) > maxSlugLen {
		return "", ErrInvalidSlug
	}

	b := []byte(slug)
	for i, c := range b {
		switch {
		case c >= 'A' && c <= 'Z':
			b[i] = c + ('a' - 'A')
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return "", ErrInvalidSlug
		}
	}

	return string(b), nil
}

func cleanTopic(topic string) (string, error) {
	topic, ok := text.Clean(topic, maxTopicLen)
	if !ok {
		return "", ErrInvalidTopic
	}

	return topic, nil
}
