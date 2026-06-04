package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"architecture-pro-warmhouse/apps/telemetry/internal/model"
	"architecture-pro-warmhouse/apps/telemetry/internal/trace"
)

var ErrBadValue = errors.New("bad value")

type TelemetryStore interface {
	Save(ctx context.Context, value model.DeviceValue) error
}

type TriggerSink interface {
	AddValue(ctx context.Context, value model.DeviceValue) error
	UpdateTrigger(ctx context.Context, trigger model.Trigger) error
}

type TriggerPublisher interface {
	Publish(ctx context.Context, event model.TriggerOccurred) error
}

type TelemetryService struct {
	store       TelemetryStore
	triggerSink TriggerSink
	logger      *slog.Logger
}

func NewTelemetryService(store TelemetryStore, triggerSink TriggerSink, logger *slog.Logger) *TelemetryService {
	if logger == nil {
		logger = slog.Default()
	}
	return &TelemetryService{store: store, triggerSink: triggerSink, logger: logger}
}

func (s *TelemetryService) Save(ctx context.Context, deviceID string, value float32) error {
	s.logger.DebugContext(ctx, "save telemetry requested", "trace_id", trace.FromContext(ctx), "device_id", deviceID, "value", value)
	if strings.TrimSpace(deviceID) == "" {
		return ErrBadValue
	}
	deviceValue := model.DeviceValue{
		DeviceID:   deviceID,
		Value:      value,
		OccurredAt: time.Now().UTC(),
	}
	if err := s.store.Save(ctx, deviceValue); err != nil {
		s.logger.ErrorContext(ctx, "save telemetry failed", "trace_id", trace.FromContext(ctx), "device_id", deviceID, "error", err)
		return err
	}
	if err := s.triggerSink.AddValue(ctx, deviceValue); err != nil {
		s.logger.ErrorContext(ctx, "enqueue telemetry for triggers failed", "trace_id", trace.FromContext(ctx), "device_id", deviceID, "error", err)
		return err
	}
	s.logger.InfoContext(ctx, "telemetry accepted", "trace_id", trace.FromContext(ctx), "device_id", deviceID)
	return nil
}

type TriggersWorker struct {
	publisher TriggerPublisher
	logger    *slog.Logger

	mu        sync.RWMutex
	triggers  []model.Trigger
	telemetry map[string]model.DeviceValue
	buffer    chan model.DeviceValue
}

func NewTriggersWorker(publisher TriggerPublisher, triggers []model.Trigger, logger *slog.Logger) *TriggersWorker {
	if logger == nil {
		logger = slog.Default()
	}
	worker := &TriggersWorker{
		publisher: publisher,
		logger:    logger,
		triggers:  make([]model.Trigger, 0, len(triggers)),
		telemetry: make(map[string]model.DeviceValue),
		buffer:    make(chan model.DeviceValue, 256),
	}
	for _, trigger := range triggers {
		_ = worker.UpdateTrigger(context.Background(), trigger)
	}
	return worker
}

func (w *TriggersWorker) AddValue(ctx context.Context, value model.DeviceValue) error {
	w.logger.DebugContext(ctx, "add telemetry value to trigger worker", "trace_id", trace.FromContext(ctx), "device_id", value.DeviceID)
	select {
	case w.buffer <- value:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return w.process(ctx, value)
	}
}

func (w *TriggersWorker) UpdateTrigger(ctx context.Context, trigger model.Trigger) error {
	w.logger.DebugContext(ctx, "update trigger in worker", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID, "type", trigger.Type, "value", trigger.Value)
	if strings.TrimSpace(trigger.TriggerID) == "" {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for i, existing := range w.triggers {
		if existing.TriggerID == trigger.TriggerID {
			w.triggers[i] = trigger
			w.logger.InfoContext(ctx, "trigger updated in worker", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID)
			return nil
		}
	}
	w.triggers = append(w.triggers, trigger)
	w.logger.InfoContext(ctx, "trigger added to worker", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID)
	return nil
}

func (w *TriggersWorker) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case value := <-w.buffer:
			if err := w.process(ctx, value); err != nil {
				return err
			}
		}
	}
}

func (w *TriggersWorker) process(ctx context.Context, value model.DeviceValue) error {
	w.mu.Lock()
	w.telemetry[value.DeviceID] = value
	triggers := append([]model.Trigger(nil), w.triggers...)
	w.mu.Unlock()

	for _, trigger := range triggers {
		if matches(trigger.Type, value.Value, trigger.Value) {
			w.logger.DebugContext(ctx, "trigger matched telemetry", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID, "device_id", value.DeviceID)
			if err := w.publish(ctx, model.TriggerOccurred{
				TriggerID:  trigger.TriggerID,
				OccurredAt: value.OccurredAt,
			}); err != nil {
				w.logger.ErrorContext(ctx, "publish trigger occurred failed", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID, "error", err)
				return err
			}
			w.logger.InfoContext(ctx, "trigger occurred published", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID)
		}
	}
	return nil
}

func (w *TriggersWorker) publish(ctx context.Context, event model.TriggerOccurred) error {
	return w.publisher.Publish(ctx, event)
}

type MessageHandler struct {
	triggerSink TriggerSink
	logger      *slog.Logger
}

func NewMessageHandler(triggerSink TriggerSink, logger *slog.Logger) *MessageHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &MessageHandler{triggerSink: triggerSink, logger: logger}
}

func (h *MessageHandler) Handle(ctx context.Context, event model.TriggerUpdated) error {
	h.logger.DebugContext(ctx, "trigger updated event received", "trace_id", trace.FromContext(ctx), "trigger_id", event.Trigger.TriggerID)
	if err := h.triggerSink.UpdateTrigger(ctx, event.Trigger); err != nil {
		h.logger.ErrorContext(ctx, "trigger updated event failed", "trace_id", trace.FromContext(ctx), "trigger_id", event.Trigger.TriggerID, "error", err)
		return err
	}
	h.logger.InfoContext(ctx, "trigger updated event applied", "trace_id", trace.FromContext(ctx), "trigger_id", event.Trigger.TriggerID)
	return nil
}

func matches(kind string, got, want float32) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "gt", "greater_than", "above", ">":
		return got > want
	case "gte", "greater_or_equal", ">=":
		return got >= want
	case "lt", "less_than", "below", "<":
		return got < want
	case "lte", "less_or_equal", "<=":
		return got <= want
	case "eq", "equals", "=":
		return got == want
	default:
		return got >= want
	}
}
