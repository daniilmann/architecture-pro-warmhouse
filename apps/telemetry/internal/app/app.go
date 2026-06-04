package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"architecture-pro-warmhouse/apps/telemetry/internal/config"
	"architecture-pro-warmhouse/apps/telemetry/internal/devicesclient"
	"architecture-pro-warmhouse/apps/telemetry/internal/httpx"
	"architecture-pro-warmhouse/apps/telemetry/internal/logx"
	"architecture-pro-warmhouse/apps/telemetry/internal/natsx"
	"architecture-pro-warmhouse/apps/telemetry/internal/repository"
	"architecture-pro-warmhouse/apps/telemetry/internal/service"
	"architecture-pro-warmhouse/apps/telemetry/internal/trace"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TelemetryModule struct {
	controller *httpx.TelemetryController
	repository *repository.TelemetryCachedRepository
	worker     *service.TriggersWorker

	server *http.Server
	broker *natsx.Bus
	logger *slog.Logger
}

func NewTelemetryModule(ctx context.Context, cfg config.Config, db *pgxpool.Pool, broker *natsx.Bus, logger *slog.Logger) (*TelemetryModule, error) {
	repo := repository.NewTelemetryCachedRepository(db, cfg.RepositoryCapacity, cfg.RepositoryBatch)
	if err := repo.Migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate telemetry: %w", err)
	}

	triggerClient := devicesclient.NewDevicesClient(cfg.DevicesTriggersURL)
	triggers, err := triggerClient.GetTriggers(ctx)
	if err != nil {
		logger.Warn("initial trigger load failed", "error", err)
	}

	publisher := natsx.NewNATSMessagePublisher(broker)
	worker := service.NewTriggersWorker(publisher, triggers, logger)
	telemetryService := service.NewTelemetryService(repo, worker, logger)
	controller := httpx.NewTelemetryController(telemetryService)
	messageHandler := service.NewMessageHandler(worker, logger)
	if err := broker.SubscribeTriggerUpdated(ctx, logger, messageHandler.Handle); err != nil {
		return nil, fmt.Errorf("subscribe trigger updated: %w", err)
	}

	return &TelemetryModule{
		controller: controller,
		repository: repo,
		worker:     worker,
		server: &http.Server{
			Addr:              cfg.Addr,
			Handler:           trace.Middleware(controller.Routes()),
			ReadHeaderTimeout: 5 * time.Second,
		},
		broker: broker,
		logger: logger,
	}, nil
}

func (m *TelemetryModule) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		if err := m.repository.Run(ctx); err != nil && ctx.Err() == nil {
			errCh <- fmt.Errorf("telemetry repository stopped: %w", err)
		}
	}()
	go func() {
		if err := m.worker.Run(ctx); err != nil && ctx.Err() == nil {
			errCh <- fmt.Errorf("triggers worker stopped: %w", err)
		}
	}()
	go func() {
		m.logger.Info("telemetry listening", "addr", m.server.Addr)
		errCh <- m.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return m.server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

func Run(ctx context.Context) error {
	cfg := config.Load()
	logger := logx.New(cfg.LogMode)
	slog.SetDefault(logger)

	db, err := repository.Connect(ctx, cfg.DSN)
	if err != nil {
		return err
	}
	defer db.Close()

	bus, err := natsx.Connect(cfg.NATSURL)
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}
	defer bus.Close()

	module, err := NewTelemetryModule(ctx, cfg, db, bus, logger)
	if err != nil {
		return err
	}
	return module.Run(ctx)
}
