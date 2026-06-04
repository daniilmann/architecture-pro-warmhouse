package mailstub

import (
	"context"
	"log/slog"

	"architecture-pro-warmhouse/apps/iam/internal/trace"
)

type Provider struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Provider {
	if logger == nil {
		logger = slog.Default()
	}
	return &Provider{logger: logger}
}

func (p *Provider) SendPassword(ctx context.Context, email, password string) error {
	p.logger.InfoContext(ctx, "mail provider stub sent password", "trace_id", trace.FromContext(ctx), "email", email)
	p.logger.DebugContext(ctx, "mail provider stub payload prepared", "trace_id", trace.FromContext(ctx), "email", email, "password_length", len(password))
	return nil
}
