package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/makxtr/rooms/backend/internal/session"
)

type Storage struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Storage {
	return &Storage{pool: pool}
}

func (s *Storage) Create(ctx context.Context, sess *session.Session) error {
	const query = `
		INSERT INTO sessions (id, nickname, created_at)
		VALUES ($1, $2, $3)`

	_, err := s.pool.Exec(ctx, query, sess.ID(), sess.Nickname(), sess.CreatedAt())

	return err
}

func (s *Storage) Get(ctx context.Context, id string) (*session.Session, error) {
	const query = `
		SELECT nickname, created_at
		FROM sessions
		WHERE id = $1`

	return scanSession(s.pool.QueryRow(ctx, query, id), id)
}

func (s *Storage) Update(ctx context.Context, id string, fn func(*session.Session) error) (*session.Session, error) {
	const selectQuery = `
		SELECT nickname, created_at
		FROM sessions
		WHERE id = $1
		FOR UPDATE`

	const updateQuery = `
		UPDATE sessions
		SET nickname = $2
		WHERE id = $1`

	var sess *session.Session

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error

		sess, err = scanSession(tx.QueryRow(ctx, selectQuery, id), id)
		if err != nil {
			return err
		}

		if err := fn(sess); err != nil {
			return err
		}

		_, err = tx.Exec(ctx, updateQuery, id, sess.Nickname())

		return err
	})
	if err != nil {
		return nil, err
	}

	return sess, nil
}

func scanSession(row pgx.Row, id string) (*session.Session, error) {
	var (
		nickname  string
		createdAt time.Time
	)

	err := row.Scan(&nickname, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, session.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return session.Restore(id, nickname, createdAt.UTC()), nil
}
