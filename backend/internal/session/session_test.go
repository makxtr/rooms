package session

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var created = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

func TestNew(t *testing.T) {
	tests := []struct {
		name         string
		nickname     string
		wantNickname string
		wantErr      error
	}{
		{name: "plain", nickname: "maks", wantNickname: "maks"},
		{name: "trims spaces", nickname: "  maks\n", wantNickname: "maks"},
		{name: "keeps inner space", nickname: "big maks", wantNickname: "big maks"},
		{name: "cyrillic", nickname: "Макс", wantNickname: "Макс"},
		{name: "emoji", nickname: "🦊", wantNickname: "🦊"},
		{name: "one rune", nickname: "a", wantNickname: "a"},
		{name: "32 runes", nickname: strings.Repeat("я", 32), wantNickname: strings.Repeat("я", 32)},
		{name: "33 runes", nickname: strings.Repeat("я", 33), wantErr: ErrInvalidNickname},
		{name: "32 runes after trim", nickname: " " + strings.Repeat("a", 32) + " ", wantNickname: strings.Repeat("a", 32)},
		{name: "empty", nickname: "", wantErr: ErrInvalidNickname},
		{name: "only spaces", nickname: " \t ", wantErr: ErrInvalidNickname},
		{name: "tab inside", nickname: "ma\tks", wantErr: ErrInvalidNickname},
		{name: "newline inside", nickname: "ma\nks", wantErr: ErrInvalidNickname},
		{name: "line separator inside", nickname: "ma\u2028ks", wantErr: ErrInvalidNickname},
		{name: "paragraph separator inside", nickname: "ma\u2029ks", wantErr: ErrInvalidNickname},
		{name: "line separator at the end is trimmed", nickname: "maks\u2028", wantNickname: "maks"},
		{name: "zero width space", nickname: "ma\u200bks", wantErr: ErrInvalidNickname},
		{name: "right-to-left override", nickname: "\u202eskam", wantErr: ErrInvalidNickname},
		{name: "invalid utf-8", nickname: "ma\xffks", wantErr: ErrInvalidNickname},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, token, err := New(tt.nickname, created)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if got != nil || token != "" {
					t.Errorf("New() = %+v, token %q, want nil and empty on error", got, token)
				}
				return
			}

			if got.ID() == "" {
				t.Error("ID() is empty")
			}
			if got.Nickname() != tt.wantNickname {
				t.Errorf("Nickname() = %q, want %q", got.Nickname(), tt.wantNickname)
			}
			if !got.CreatedAt().Equal(created) {
				t.Errorf("CreatedAt() = %v, want %v", got.CreatedAt(), created)
			}
			if token == "" {
				t.Fatal("token is empty")
			}
			if got.TokenHash() != HashToken(token) {
				t.Errorf("TokenHash() = %q, want the hash of the returned token", got.TokenHash())
			}
			if got.TokenHash() == token || got.ID() == token {
				t.Error("the token must differ from its hash and from the ID")
			}
		})
	}
}

func TestNewUniqueID(t *testing.T) {
	a := mustNew(t, "a")
	b := mustNew(t, "b")

	if a.ID() == b.ID() {
		t.Errorf("two sessions got the same ID %q", a.ID())
	}
}

func TestNewUniqueToken(t *testing.T) {
	_, a, err := New("a", created)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, b, err := New("a", created)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if a == b {
		t.Errorf("two sessions got the same token %q", a)
	}
}

func TestHashToken(t *testing.T) {
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

	if got := HashToken("abc"); got != want {
		t.Errorf("HashToken(%q) = %q, want %q", "abc", got, want)
	}
	if HashToken("abc") == HashToken("abd") {
		t.Error("different tokens got the same hash")
	}
}

func TestRestore(t *testing.T) {
	got := Restore("id-1", "maks", "hash-1", created)

	if got.ID() != "id-1" || got.Nickname() != "maks" || got.TokenHash() != "hash-1" || !got.CreatedAt().Equal(created) {
		t.Errorf("Restore() = %+v", got)
	}
}

func TestRename(t *testing.T) {
	s := mustNew(t, "maks")

	if err := s.Rename("  Макс "); err != nil {
		t.Fatalf("Rename() error = %v", err)
	}
	if s.Nickname() != "Макс" {
		t.Errorf("Nickname() = %q, want %q", s.Nickname(), "Макс")
	}
}

func TestRenameInvalidKeepsNickname(t *testing.T) {
	s := mustNew(t, "maks")

	err := s.Rename(" ")
	if !errors.Is(err, ErrInvalidNickname) {
		t.Fatalf("Rename() error = %v, want %v", err, ErrInvalidNickname)
	}
	if s.Nickname() != "maks" {
		t.Errorf("Nickname() = %q, want %q", s.Nickname(), "maks")
	}
}

func mustNew(t *testing.T, nickname string) *Session {
	t.Helper()

	s, _, err := New(nickname, created)
	if err != nil {
		t.Fatalf("New(%q) error = %v", nickname, err)
	}

	return s
}
