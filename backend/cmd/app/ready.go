package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const readyTimeout = time.Second

func readyHandler(log *slog.Logger, ping func(context.Context) error, timeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		if err := ping(ctx); err != nil {
			log.WarnContext(r.Context(), "not ready", "err", err)
			http.Error(w, "not ready", http.StatusServiceUnavailable)

			return
		}

		_, _ = w.Write([]byte("OK"))
	}
}
