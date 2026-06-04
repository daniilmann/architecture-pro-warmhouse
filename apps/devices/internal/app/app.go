package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"architecture-pro-warmhouse/apps/devices/internal/config"
	"architecture-pro-warmhouse/apps/devices/internal/httpx"
	"architecture-pro-warmhouse/apps/devices/internal/iamclient"
	"architecture-pro-warmhouse/apps/devices/internal/logx"
	"architecture-pro-warmhouse/apps/devices/internal/natsx"
	"architecture-pro-warmhouse/apps/devices/internal/repository"
	"architecture-pro-warmhouse/apps/devices/internal/service"
	"architecture-pro-warmhouse/apps/devices/internal/trace"
	"architecture-pro-warmhouse/apps/devices/internal/videostub"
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

	repo := repository.New(db)
	if err := repo.Migrate(ctx); err != nil {
		return fmt.Errorf("migrate devices: %w", err)
	}

	bus, err := natsx.Connect(cfg.NATSURL)
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}
	defer bus.Close()

	svc := service.New(repo, bus, logger)
	if err := bus.SubscribeTriggerOccurred(ctx, logger, svc.ApplyTriggerOccurred); err != nil {
		return fmt.Errorf("subscribe trigger occurred: %w", err)
	}
	videostub.New(logger).Start(ctx)

	handler := httpx.NewHandler(svc, iamclient.New(cfg.IAMValidateURL))
	server := &http.Server{Addr: cfg.Addr, Handler: trace.Middleware(handler.Routes()), ReadHeaderTimeout: 5 * time.Second}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("devices listening", "addr", cfg.Addr)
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
