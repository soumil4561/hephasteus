package logger

import (
	"log/slog"
	"os"
)

type LogOutputFormat string

const (
	LogOutputFormatText LogOutputFormat = "text"
	LogOutputFormatJSON LogOutputFormat = "json"
)

type Config struct {
	Level           string
	Env             *string
	LogOutputFormat *LogOutputFormat
}

func New(cfg Config) *slog.Logger {
	var level slog.Level

	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: level,
	}

	if cfg.LogOutputFormat != nil {
		if *cfg.LogOutputFormat == LogOutputFormatJSON {
			return slog.New(slog.NewJSONHandler(os.Stderr, opts))
		}
		return slog.New(slog.NewTextHandler(os.Stderr, opts))
	}

	if cfg.Env != nil && (*cfg.Env == "development" || *cfg.Env == "local") {
		return slog.New(slog.NewTextHandler(os.Stderr, opts))
	}

	return slog.New(slog.NewJSONHandler(os.Stderr, opts))
}
