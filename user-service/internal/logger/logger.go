package logger

import (
	"log/slog"
	"os"
)

func New(level string) *slog.Logger {
	var logLevel slog.Level

	switch level {
	case "DEBUG":
		logLevel = slog.LevelDebug

	case "WARN":
		logLevel = slog.LevelWarn

	case "ERROR":
		logLevel = slog.LevelError

	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	return slog.New(handler)
}
