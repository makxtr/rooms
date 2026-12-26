package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

const (
	FormatText = "text"
	FormatJSON = "json"
)

type HTTP struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ShutdownTimeout   time.Duration
	CookieSecure      bool
}

type Log struct {
	LogLevel  slog.Level
	LogFormat string
}

type Postgres struct {
	URL string
}

type Config struct {
	HTTP     HTTP
	Log      Log
	Postgres Postgres
}

func Load() (Config, error) {
	var cfg Config
	var err error

	cfg.HTTP.Addr = envString("HTTP_ADDR", ":8080")

	cfg.HTTP.ReadHeaderTimeout, err = envDuration("HTTP_READ_HEADER_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}

	cfg.HTTP.ShutdownTimeout, err = envDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	cfg.HTTP.CookieSecure, err = envBool("COOKIE_SECURE", true)
	if err != nil {
		return Config{}, err
	}

	cfg.Log.LogLevel, err = envLevel("LOG_LEVEL", slog.LevelInfo)
	if err != nil {
		return Config{}, err
	}

	cfg.Log.LogFormat = envString("LOG_FORMAT", FormatText)
	if cfg.Log.LogFormat != FormatText && cfg.Log.LogFormat != FormatJSON {
		return Config{}, fmt.Errorf("LOG_FORMAT=%q: want %q or %q", cfg.Log.LogFormat, FormatText, FormatJSON)
	}

	cfg.Postgres.URL = envString("DATABASE_URL", "")

	return cfg, nil
}

func envString(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}

	return v
}

func envDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}

	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s=%q: %w", key, v, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s=%q: must be positive", key, v)
	}

	return d, nil
}

func envBool(key string, def bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}

	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s=%q: %w", key, v, err)
	}

	return b, nil
}

func envLevel(key string, def slog.Level) (slog.Level, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}

	var l slog.Level
	if err := l.UnmarshalText([]byte(v)); err != nil {
		return 0, fmt.Errorf("%s=%q: %w", key, v, err)
	}

	return l, nil
}
