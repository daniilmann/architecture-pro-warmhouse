package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"architecture-pro-warmhouse/apps/iam/internal/config"
	"architecture-pro-warmhouse/apps/iam/internal/httpx"
	tokenjwt "architecture-pro-warmhouse/apps/iam/internal/jwt"
	"architecture-pro-warmhouse/apps/iam/internal/logx"
	"architecture-pro-warmhouse/apps/iam/internal/mailstub"
	"architecture-pro-warmhouse/apps/iam/internal/repository"
	"architecture-pro-warmhouse/apps/iam/internal/service"
	"architecture-pro-warmhouse/apps/iam/internal/trace"
)

func Run(ctx context.Context) error {
	cfg := config.Load()
	logger := logx.New(cfg.LogMode)
	slog.SetDefault(logger)

	db, err := repository.Connect(ctx, cfg.DSN)
	if err != nil {
		return err
	}
	defer db.Close()

	users := repository.NewUsers(db)
	if err := users.Migrate(ctx); err != nil {
		return fmt.Errorf("migrate users: %w", err)
	}

	auth := service.NewAuth(users, tokenjwt.NewManager(cfg.JWTSecret), cfg.DefaultTenant, cfg.AccessTTL, cfg.RefreshTTL, mailstub.New(logger), logger)
	handler := httpx.NewAuthHandler(auth)
	server := &http.Server{Addr: cfg.Addr, Handler: trace.Middleware(handler.Routes()), ReadHeaderTimeout: 5 * time.Second}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("iam listening", "addr", cfg.Addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}
