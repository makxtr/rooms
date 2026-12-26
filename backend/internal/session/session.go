package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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
	tokenHash string
	createdAt time.Time
}

func New(nickname string, now time.Time) (*Session, string, error) {
	nickname, err := cleanNickname(nickname)
	if err != nil {
		return nil, "", err
	}

	token := rand.Text()

	return &Session{
		id:        rand.Text(),
		nickname:  nickname,
		tokenHash: HashToken(token),
		createdAt: now,
	}, token, nil
}

func Restore(id, nickname, tokenHash string, createdAt time.Time) *Session {
	return &Session{
		id:        id,
		nickname:  nickname,
		tokenHash: tokenHash,
		createdAt: createdAt,
	}
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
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
func (s *Session) TokenHash() string    { return s.tokenHash }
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
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return "", ErrInvalidNickname
		}
	}

	return nickname, nil
}
