package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/makxtr/rooms/backend/internal/config"
	"github.com/makxtr/rooms/backend/internal/session/adapter/memory"
	"github.com/makxtr/rooms/backend/internal/session/adapter/postgres"
	"github.com/makxtr/rooms/backend/internal/session/usecase"
)

const postgresPingTimeout = 5 * time.Second

type storage struct {
	sessions usecase.Storage
	ping     func(context.Context) error
	close    func()
}

func newStorage(ctx context.Context, log *slog.Logger, cfg config.Postgres) (storage, error) {
	if cfg.URL == "" {
		log.InfoContext(ctx, "storage ready", "kind", "memory")

		return storage{
			sessions: memory.New(),
			ping:     func(context.Context) error { return nil },
			close:    func() {},
		}, nil
	}

	pool, err := connectPostgres(ctx, cfg.URL)
	if err != nil {
		return storage{}, fmt.Errorf("connect postgres: %w", err)
	}

	log.InfoContext(ctx, "storage ready", "kind", "postgres")

	return storage{
		sessions: postgres.New(pool),
		ping:     pool.Ping,
		close:    pool.Close,
	}, nil
}

func connectPostgres(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, postgresPingTimeout)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	return pool, nil
}
