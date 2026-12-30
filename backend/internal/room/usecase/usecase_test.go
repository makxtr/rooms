package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/makxtr/rooms/backend/internal/room"
)

const (
	creator  = "creator-id"
	stranger = "stranger-id"
)

var (
	now        = time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	errStorage = errors.New("storage is down")
)

type fakeStorage struct {
	rooms   map[string]room.Room
	saves   int
	saveErr error
}

func (f *fakeStorage) Create(_ context.Context, r *room.Room) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	if _, ok := f.rooms[r.Slug()]; ok {
		return room.ErrSlugTaken
	}

	f.rooms[r.Slug()] = *r
	f.saves++

	return nil
}

func (f *fakeStorage) Get(_ context.Context, slug string) (*room.Room, error) {
	r, ok := f.rooms[slug]
	if !ok {
		return nil, room.ErrNotFound
	}

	return &r, nil
}

func (f *fakeStorage) Update(_ context.Context, slug string, fn func(*room.Room) error) (*room.Room, error) {
	r, ok := f.rooms[slug]
	if !ok {
		return nil, room.ErrNotFound
	}

	if err := fn(&r); err != nil {
		return nil, err
	}
	if f.saveErr != nil {
		return nil, f.saveErr
	}

	f.rooms[slug] = r
	f.saves++

	return &r, nil
}

func newService() (*Service, *fakeStorage) {
	storage := &fakeStorage{rooms: map[string]room.Room{}}

	return New(storage, func() time.Time { return now }), storage
}

func mustCreate(t *testing.T, s *Service, slug string) *room.Room {
	t.Helper()

	r, err := s.Create(context.Background(), creator, slug)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	return r
}

func TestCreate(t *testing.T) {
	s, storage := newService()

	got := mustCreate(t, s, "MuSiC")

	if got.Slug() != "music" || got.Topic() != "#music" || got.CreatorID() != creator || !got.CreatedAt().Equal(now) {
		t.Errorf("Create() = %+v", got)
	}

	stored, ok := storage.rooms["music"]
	if !ok {
		t.Fatal("room is not stored")
	}
	if stored.CreatorID() != creator {
		t.Errorf("stored CreatorID() = %q, want %q", stored.CreatorID(), creator)
	}
}

func TestCreateRandomSlug(t *testing.T) {
	s, storage := newService()

	first := mustCreate(t, s, "")
	second := mustCreate(t, s, "")

	if len(first.Slug()) != randomSlugLen {
		t.Errorf("Slug() = %q, want %d characters", first.Slug(), randomSlugLen)
	}
	if first.Slug() == second.Slug() {
		t.Errorf("two rooms got the same slug %q", first.Slug())
	}
	if first.Topic() != "#"+first.Slug() {
		t.Errorf("Topic() = %q, want %q", first.Topic(), "#"+first.Slug())
	}
	if len(storage.rooms) != 2 {
		t.Errorf("stored %d rooms, want 2", len(storage.rooms))
	}
}

func TestRandomSlugIsValid(t *testing.T) {
	for range 1000 {
		slug := randomSlug()

		clean, err := room.CleanSlug(slug)
		if err != nil {
			t.Fatalf("CleanSlug(%q) error = %v", slug, err)
		}
		if clean != slug {
			t.Fatalf("CleanSlug(%q) = %q, want it unchanged", slug, clean)
		}
	}
}

func TestCreateErrors(t *testing.T) {
	tests := []struct {
		name      string
		creatorID string
		slug      string
		wantErr   error
	}{
		{name: "invalid slug", creatorID: creator, slug: "my room", wantErr: room.ErrInvalidSlug},
		{name: "empty creator", creatorID: "", slug: "music", wantErr: room.ErrEmptyCreator},
		{name: "empty creator and slug", creatorID: "", slug: "", wantErr: room.ErrEmptyCreator},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, storage := newService()

			got, err := s.Create(context.Background(), tt.creatorID, tt.slug)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, tt.wantErr)
			}
			if got != nil {
				t.Errorf("Create() = %+v, want nil on error", got)
			}
			if storage.saves != 0 {
				t.Errorf("storage saved %d times, want 0", storage.saves)
			}
		})
	}
}

func TestCreateSlugTaken(t *testing.T) {
	s, storage := newService()
	mustCreate(t, s, "music")

	got, err := s.Create(context.Background(), stranger, "Music")
	if !errors.Is(err, room.ErrSlugTaken) {
		t.Fatalf("Create() error = %v, want %v", err, room.ErrSlugTaken)
	}
	if got != nil {
		t.Errorf("Create() = %+v, want nil on error", got)
	}

	if stored := storage.rooms["music"]; stored.CreatorID() != creator {
		t.Errorf("stored CreatorID() = %q, want %q", stored.CreatorID(), creator)
	}
}

func TestCreateStorageError(t *testing.T) {
	s, storage := newService()
	storage.saveErr = errStorage

	if _, err := s.Create(context.Background(), creator, "music"); !errors.Is(err, errStorage) {
		t.Fatalf("Create() error = %v, want %v", err, errStorage)
	}
}

func TestGet(t *testing.T) {
	s, _ := newService()
	mustCreate(t, s, "music")

	for _, slug := range []string{"music", "MuSiC"} {
		got, err := s.Get(context.Background(), slug)
		if err != nil {
			t.Fatalf("Get(%q) error = %v", slug, err)
		}
		if got.Slug() != "music" {
			t.Errorf("Get(%q).Slug() = %q, want %q", slug, got.Slug(), "music")
		}
	}
}

func TestGetErrors(t *testing.T) {
	s, _ := newService()
	mustCreate(t, s, "music")

	tests := []struct {
		name    string
		slug    string
		wantErr error
	}{
		{name: "unknown", slug: "movies", wantErr: room.ErrNotFound},
		{name: "invalid slug", slug: "my room", wantErr: room.ErrInvalidSlug},
		{name: "empty slug", slug: "", wantErr: room.ErrInvalidSlug},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Get(context.Background(), tt.slug)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, tt.wantErr)
			}
			if got != nil {
				t.Errorf("Get() = %+v, want nil on error", got)
			}
		})
	}
}

func TestChangeTopic(t *testing.T) {
	s, storage := newService()
	mustCreate(t, s, "music")

	got, err := s.ChangeTopic(context.Background(), "MuSiC", creator, "  Live music ")
	if err != nil {
		t.Fatalf("ChangeTopic() error = %v", err)
	}
	if got.Topic() != "Live music" {
		t.Errorf("Topic() = %q, want %q", got.Topic(), "Live music")
	}

	if stored := storage.rooms["music"]; stored.Topic() != "Live music" {
		t.Errorf("stored Topic() = %q, want %q", stored.Topic(), "Live music")
	}
}

func TestChangeTopicErrors(t *testing.T) {
	tests := []struct {
		name    string
		slug    string
		actorID string
		topic   string
		saveErr error
		wantErr error
	}{
		{name: "stranger", slug: "music", actorID: stranger, topic: "Hacked", wantErr: room.ErrForbidden},
		{name: "anonymous", slug: "music", actorID: "", topic: "Hacked", wantErr: room.ErrForbidden},
		{name: "invalid topic", slug: "music", actorID: creator, topic: " ", wantErr: room.ErrInvalidTopic},
		{name: "unknown room", slug: "movies", actorID: creator, topic: "Movies", wantErr: room.ErrNotFound},
		{name: "invalid slug", slug: "my room", actorID: creator, topic: "Hacked", wantErr: room.ErrInvalidSlug},
		{name: "storage error", slug: "music", actorID: creator, topic: "Live music", saveErr: errStorage, wantErr: errStorage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, storage := newService()
			mustCreate(t, s, "music")
			storage.saveErr = tt.saveErr

			got, err := s.ChangeTopic(context.Background(), tt.slug, tt.actorID, tt.topic)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ChangeTopic() error = %v, want %v", err, tt.wantErr)
			}
			if got != nil {
				t.Errorf("ChangeTopic() = %+v, want nil on error", got)
			}

			if stored := storage.rooms["music"]; stored.Topic() != "#music" {
				t.Errorf("stored Topic() = %q, want %q", stored.Topic(), "#music")
			}
		})
	}
}
