package session

import (
	"crypto/rand"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxNicknameLen = 32

var (
	ErrInvalidNickname = errors.New("nickname must be 1 to 32 characters without control or invisible characters")
	ErrNotFound        = errors.New("session not found")
)

type Session struct {
	id        string
	nickname  string
	createdAt time.Time
}

func New(nickname string, now time.Time) (*Session, error) {
	nickname, err := cleanNickname(nickname)
	if err != nil {
		return nil, err
	}

	return &Session{
		id:        rand.Text(),
		nickname:  nickname,
		createdAt: now,
	}, nil
}

func Restore(id, nickname string, createdAt time.Time) *Session {
	return &Session{
		id:        id,
		nickname:  nickname,
		createdAt: createdAt,
	}
}

func (s *Session) Rename(nickname string) error {
	nickname, err := cleanNickname(nickname)
	if err != nil {
		return err
	}

	s.nickname = nickname

	return nil
}

func (s *Session) ID() string           { return s.id }
func (s *Session) Nickname() string     { return s.nickname }
func (s *Session) CreatedAt() time.Time { return s.createdAt }

func cleanNickname(nickname string) (string, error) {
	if !utf8.ValidString(nickname) {
		return "", ErrInvalidNickname
	}

	nickname = strings.TrimSpace(nickname)

	n := utf8.RuneCountInString(nickname)
	if n == 0 || n > maxNicknameLen {
		return "", ErrInvalidNickname
	}

	for _, r := range nickname {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "", ErrInvalidNickname
		}
	}

	return nickname, nil
}
