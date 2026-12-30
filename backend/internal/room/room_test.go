package room

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const creator = "creator-id"

var created = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		slug     string
		wantSlug string
		wantErr  error
	}{
		{name: "plain", slug: "music", wantSlug: "music"},
		{name: "lowercases", slug: "MuSiC", wantSlug: "music"},
		{name: "digits hyphen underscore", slug: "go_2026-chat", wantSlug: "go_2026-chat"},
		{name: "3 characters", slug: "abc", wantSlug: "abc"},
		{name: "2 characters", slug: "ab", wantErr: ErrInvalidSlug},
		{name: "32 characters", slug: strings.Repeat("a", 32), wantSlug: strings.Repeat("a", 32)},
		{name: "33 characters", slug: strings.Repeat("a", 33), wantErr: ErrInvalidSlug},
		{name: "empty", slug: "", wantErr: ErrInvalidSlug},
		{name: "space inside", slug: "my room", wantErr: ErrInvalidSlug},
		{name: "spaces around are not trimmed", slug: " music ", wantErr: ErrInvalidSlug},
		{name: "cyrillic", slug: "музыка", wantErr: ErrInvalidSlug},
		{name: "slash", slug: "a/b/c", wantErr: ErrInvalidSlug},
		{name: "hash sign", slug: "#music", wantErr: ErrInvalidSlug},
		{name: "plus", slug: "c++", wantErr: ErrInvalidSlug},
		{name: "kelvin sign is not k", slug: "\u212aing", wantErr: ErrInvalidSlug},
		{name: "invalid utf-8", slug: "mu\xffsic", wantErr: ErrInvalidSlug},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := New(tt.slug, creator, created)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if got != nil {
					t.Errorf("New() = %+v, want nil on error", got)
				}
				return
			}

			if got.Slug() != tt.wantSlug {
				t.Errorf("Slug() = %q, want %q", got.Slug(), tt.wantSlug)
			}
			if got.Topic() != "#"+tt.wantSlug {
				t.Errorf("Topic() = %q, want %q", got.Topic(), "#"+tt.wantSlug)
			}
			if got.CreatorID() != creator {
				t.Errorf("CreatorID() = %q, want %q", got.CreatorID(), creator)
			}
			if !got.CreatedAt().Equal(created) {
				t.Errorf("CreatedAt() = %v, want %v", got.CreatedAt(), created)
			}
		})
	}
}

func TestNewEmptyCreator(t *testing.T) {
	_, err := New("music", "", created)

	if !errors.Is(err, ErrEmptyCreator) {
		t.Fatalf("New() error = %v, want %v", err, ErrEmptyCreator)
	}
}

func TestRestore(t *testing.T) {
	got := Restore("music", "Live music", creator, created)

	if got.Slug() != "music" || got.Topic() != "Live music" || got.CreatorID() != creator || !got.CreatedAt().Equal(created) {
		t.Errorf("Restore() = %+v", got)
	}
}

func TestChangeTopic(t *testing.T) {
	tests := []struct {
		name      string
		topic     string
		wantTopic string
		wantErr   error
	}{
		{name: "plain", topic: "Live music", wantTopic: "Live music"},
		{name: "trims spaces", topic: "  Live music\n", wantTopic: "Live music"},
		{name: "cyrillic and emoji", topic: "Музыка 🎸", wantTopic: "Музыка 🎸"},
		{name: "100 runes", topic: strings.Repeat("я", 100), wantTopic: strings.Repeat("я", 100)},
		{name: "101 runes", topic: strings.Repeat("я", 101), wantErr: ErrInvalidTopic},
		{name: "empty", topic: "", wantErr: ErrInvalidTopic},
		{name: "only spaces", topic: " \t ", wantErr: ErrInvalidTopic},
		{name: "newline inside", topic: "Live\nmusic", wantErr: ErrInvalidTopic},
		{name: "line separator inside", topic: "Live\u2028music", wantErr: ErrInvalidTopic},
		{name: "zero width space", topic: "Live\u200bmusic", wantErr: ErrInvalidTopic},
		{name: "invalid utf-8", topic: "Live\xffmusic", wantErr: ErrInvalidTopic},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := New("music", creator, created)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			err = r.ChangeTopic(creator, tt.topic)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ChangeTopic() error = %v, want %v", err, tt.wantErr)
			}

			want := tt.wantTopic
			if tt.wantErr != nil {
				want = "#music"
			}
			if r.Topic() != want {
				t.Errorf("Topic() = %q, want %q", r.Topic(), want)
			}
		})
	}
}

func TestChangeTopicForbidden(t *testing.T) {
	r, err := New("music", creator, created)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for _, actor := range []string{"someone-else", ""} {
		if err := r.ChangeTopic(actor, "Hacked"); !errors.Is(err, ErrForbidden) {
			t.Errorf("ChangeTopic(%q) error = %v, want %v", actor, err, ErrForbidden)
		}
	}

	if err := r.ChangeTopic("someone-else", ""); !errors.Is(err, ErrForbidden) {
		t.Errorf("ChangeTopic() with invalid topic error = %v, want %v", err, ErrForbidden)
	}

	if r.Topic() != "#music" {
		t.Errorf("Topic() = %q, want %q", r.Topic(), "#music")
	}
}

func TestChangeTopicForbiddenWithoutCreator(t *testing.T) {
	rooms := map[string]*Room{
		"zero value": {},
		"restored":   Restore("music", "#music", "", created),
	}

	for name, r := range rooms {
		t.Run(name, func(t *testing.T) {
			before := r.Topic()

			if err := r.ChangeTopic("", "Hacked"); !errors.Is(err, ErrForbidden) {
				t.Errorf("ChangeTopic() error = %v, want %v", err, ErrForbidden)
			}
			if r.Topic() != before {
				t.Errorf("Topic() = %q, want %q", r.Topic(), before)
			}
		})
	}
}
