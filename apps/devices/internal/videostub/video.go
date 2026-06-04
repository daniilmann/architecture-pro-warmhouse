package videostub

import (
	"context"
	"log/slog"

	"architecture-pro-warmhouse/apps/devices/internal/trace"
)

type Service struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{logger: logger}
}

func (s *Service) Start(ctx context.Context) {
	s.logger.InfoContext(ctx, "video service stub enabled", "trace_id", trace.FromContext(ctx))
}
