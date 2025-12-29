package analysis

import (
	"log/slog"
	"os"
)

var Logger *slog.Logger

func InitLogger(quiet bool) {
	level := slog.LevelInfo
	if quiet {
		level = slog.LevelError
	}

	Logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	}))
}
