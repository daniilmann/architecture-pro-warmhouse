package logx

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
)

func New(mode string) *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToLower(mode) {
	case "debug":
		level = slog.LevelDebug
	case "error":
		level = slog.LevelError
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}

func Discard() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func Info(ctx context.Context, logger *slog.Logger, msg string, args ...any) {
	logger.InfoContext(ctx, msg, args...)
}
