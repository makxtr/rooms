package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/makxtr/rooms/backend/internal/config"
	"github.com/makxtr/rooms/backend/internal/middleware"
	"github.com/makxtr/rooms/backend/internal/session/httpapi"
	"github.com/makxtr/rooms/backend/internal/session/usecase"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("app failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := newLogger(os.Stdout, cfg.Log)
	slog.SetDefault(log)

	log.DebugContext(ctx, "config loaded",
		"http_addr", cfg.HTTP.Addr,
		"http_read_header_timeout", cfg.HTTP.ReadHeaderTimeout.String(),
		"http_shutdown_timeout", cfg.HTTP.ShutdownTimeout.String(),
		"cookie_secure", cfg.HTTP.CookieSecure,
		"log_level", cfg.Log.LogLevel.String(),
		"log_format", cfg.Log.LogFormat,
		"postgres", cfg.Postgres.URL != "",
	)
	log.InfoContext(ctx, "started")

	st, err := newStorage(ctx, log, cfg.Postgres)
	if err != nil {
		return err
	}
	defer st.close()

	sessions := usecase.New(st.sessions, func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) })

	mux := http.NewServeMux()
	httpapi.New(sessions, log, cfg.HTTP.CookieSecure).Register(mux)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.Handle("GET /ready", readyHandler(log, st.ping, readyTimeout))

	srv := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           middleware.RequestID(middleware.Log(log)(middleware.Recover(log)(mux))),
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}

	return serve(ctx, log, srv, cfg.HTTP.ShutdownTimeout)
}

func serve(ctx context.Context, log *slog.Logger, srv *http.Server, shutdownTimeout time.Duration) error {
	errs := make(chan error, 1)
	log.InfoContext(ctx, "http server started", "addr", srv.Addr)
	go func() {
		errs <- srv.ListenAndServe()
	}()

	select {
	case err := <-errs:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	log.InfoContext(ctx, "shutting down")
	err := srv.Shutdown(shutdownCtx)
	if err != nil {
		_ = srv.Close()
		return fmt.Errorf("shutting down: %w", err)
	}
	log.InfoContext(ctx, "shutdown complete")

	return nil
}
