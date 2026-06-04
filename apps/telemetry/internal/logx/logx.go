package logx

import (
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
