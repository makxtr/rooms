package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	// Empty values count as unset, so the test does not depend on the caller's environment.
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("HTTP_READ_HEADER_TIMEOUT", "")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "")
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")
	t.Setenv("DATABASE_URL", "")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := Config{
		HTTP: HTTP{
			Addr:              ":8080",
			ReadHeaderTimeout: 5 * time.Second,
			ShutdownTimeout:   10 * time.Second,
			CookieSecure:      true,
		},
		Log: Log{LogLevel: slog.LevelInfo, LogFormat: FormatText},
	}
	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("HTTP_READ_HEADER_TIMEOUT", "500ms")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "1m30s")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("LOG_LEVEL", "DEBUG")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("DATABASE_URL", "postgres://app:app@localhost:5432/app")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := Config{
		HTTP: HTTP{
			Addr:              ":9090",
			ReadHeaderTimeout: 500 * time.Millisecond,
			ShutdownTimeout:   90 * time.Second,
		},
		Log:      Log{LogLevel: slog.LevelDebug, LogFormat: FormatJSON},
		Postgres: Postgres{URL: "postgres://app:app@localhost:5432/app"},
	}
	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadInvalidValue(t *testing.T) {
	keys := []string{"HTTP_READ_HEADER_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT", "COOKIE_SECURE", "LOG_LEVEL", "LOG_FORMAT"}
	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			for _, k := range keys {
				t.Setenv(k, "")
			}
			t.Setenv(key, "abc")

			_, err := Load()
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), key) {
				t.Errorf("error %q does not name the variable %s", err, key)
			}
		})
	}
}

func TestLoadNonPositiveDuration(t *testing.T) {
	for _, key := range []string{"HTTP_READ_HEADER_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT"} {
		for _, value := range []string{"0", "0s", "-1s"} {
			t.Run(key+"="+value, func(t *testing.T) {
				for _, k := range []string{"HTTP_READ_HEADER_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT", "COOKIE_SECURE", "LOG_LEVEL", "LOG_FORMAT"} {
					t.Setenv(k, "")
				}
				t.Setenv(key, value)

				_, err := Load()
				if err == nil {
					t.Fatal("Load() error = nil, want error")
				}
				if !strings.Contains(err.Error(), key) || !strings.Contains(err.Error(), "must be positive") {
					t.Errorf("error %q does not name the variable %s and the reason", err, key)
				}
			})
		}
	}
}
