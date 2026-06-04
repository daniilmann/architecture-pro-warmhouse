package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"architecture-pro-warmhouse/apps/devices/internal/model"
	"architecture-pro-warmhouse/apps/devices/internal/natsx"
	"architecture-pro-warmhouse/apps/devices/internal/repository"
	"architecture-pro-warmhouse/apps/devices/internal/trace"
)

var (
	ErrBadRequest = errors.New("bad request")
	ErrForbidden  = errors.New("forbidden")
	ErrNotFound   = errors.New("not found")
)

type Service struct {
	repo   *repository.Repo
	bus    *natsx.Bus
	logger *slog.Logger
}

func New(repo *repository.Repo, bus *natsx.Bus, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{repo: repo, bus: bus, logger: logger}
}

func (s *Service) CreateDevice(ctx context.Context, user model.AuthUser, d model.Device) (model.Device, error) {
	s.logger.DebugContext(ctx, "create device requested", "trace_id", trace.FromContext(ctx), "tenant_id", d.TenantID, "type", d.Type)
	if d.TenantID != user.TenantID {
		return model.Device{}, ErrForbidden
	}
	if blank(d.Type, d.Name, d.State) {
		return model.Device{}, ErrBadRequest
	}
	out, err := s.repo.CreateDevice(ctx, d)
	if err != nil {
		s.logger.ErrorContext(ctx, "create device failed", "trace_id", trace.FromContext(ctx), "tenant_id", d.TenantID, "error", err)
		return model.Device{}, err
	}
	s.logger.InfoContext(ctx, "device created", "trace_id", trace.FromContext(ctx), "device_id", out.ID, "tenant_id", out.TenantID)
	return out, nil
}

func (s *Service) ListDevices(ctx context.Context, user model.AuthUser, tenantID string) ([]model.Device, error) {
	s.logger.DebugContext(ctx, "list devices requested", "trace_id", trace.FromContext(ctx), "tenant_id", tenantID)
	if tenantID == "" {
		tenantID = user.TenantID
	}
	if tenantID != user.TenantID {
		return nil, ErrForbidden
	}
	out, err := s.repo.ListDevices(ctx, tenantID)
	if err != nil {
		s.logger.ErrorContext(ctx, "list devices failed", "trace_id", trace.FromContext(ctx), "tenant_id", tenantID, "error", err)
		return nil, err
	}
	s.logger.InfoContext(ctx, "devices listed", "trace_id", trace.FromContext(ctx), "tenant_id", tenantID, "count", len(out))
	return out, nil
}

func (s *Service) UpdateDevice(ctx context.Context, user model.AuthUser, d model.Device) (model.Device, error) {
	s.logger.DebugContext(ctx, "update device requested", "trace_id", trace.FromContext(ctx), "device_id", d.ID, "tenant_id", d.TenantID)
	if d.TenantID != user.TenantID {
		return model.Device{}, ErrForbidden
	}
	if blank(d.ID, d.Type, d.Name, d.State) {
		return model.Device{}, ErrBadRequest
	}
	previous, err := s.repo.Device(ctx, d.ID)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Device{}, ErrNotFound
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "load device before update failed", "trace_id", trace.FromContext(ctx), "device_id", d.ID, "error", err)
		return model.Device{}, err
	}
	if previous.TenantID != user.TenantID {
		return model.Device{}, ErrForbidden
	}
	out, err := s.repo.UpdateDevice(ctx, d)
	if err != nil {
		s.logger.ErrorContext(ctx, "update device failed", "trace_id", trace.FromContext(ctx), "device_id", d.ID, "error", err)
		return model.Device{}, err
	}
	s.logger.InfoContext(ctx, "device updated", "trace_id", trace.FromContext(ctx), "device_id", out.ID)
	return out, nil
}

func (s *Service) PatchDevice(ctx context.Context, user model.AuthUser, id string, patch map[string]any) (model.Device, error) {
	s.logger.DebugContext(ctx, "patch device requested", "trace_id", trace.FromContext(ctx), "device_id", id, "fields", len(patch))
	if id == "" || len(patch) == 0 {
		return model.Device{}, ErrBadRequest
	}
	if !validDevicePatch(patch) {
		return model.Device{}, ErrBadRequest
	}
	previous, err := s.repo.Device(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Device{}, ErrNotFound
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "load device before patch failed", "trace_id", trace.FromContext(ctx), "device_id", id, "error", err)
		return model.Device{}, err
	}
	if previous.TenantID != user.TenantID {
		return model.Device{}, ErrForbidden
	}
	if tenantID, ok := patch["tenantId"]; ok {
		value, ok := tenantID.(string)
		if !ok {
			return model.Device{}, ErrBadRequest
		}
		if value != user.TenantID {
			return model.Device{}, ErrForbidden
		}
	}
	out, err := s.repo.PatchDevice(ctx, id, patch)
	if err != nil {
		s.logger.ErrorContext(ctx, "patch device failed", "trace_id", trace.FromContext(ctx), "device_id", id, "error", err)
		return model.Device{}, err
	}
	s.logger.InfoContext(ctx, "device patched", "trace_id", trace.FromContext(ctx), "device_id", out.ID)
	return out, nil
}

func (s *Service) ListScenarios(ctx context.Context, user model.AuthUser, tenantID, deviceID string) ([]model.Scenario, error) {
	s.logger.DebugContext(ctx, "list scenarios requested", "trace_id", trace.FromContext(ctx), "tenant_id", tenantID, "device_id", deviceID)
	if tenantID == "" {
		tenantID = user.TenantID
	}
	if tenantID != user.TenantID {
		return nil, ErrForbidden
	}
	out, err := s.repo.ListScenarios(ctx, tenantID, deviceID)
	if err != nil {
		s.logger.ErrorContext(ctx, "list scenarios failed", "trace_id", trace.FromContext(ctx), "tenant_id", tenantID, "device_id", deviceID, "error", err)
		return nil, err
	}
	s.logger.InfoContext(ctx, "scenarios listed", "trace_id", trace.FromContext(ctx), "tenant_id", tenantID, "count", len(out))
	return out, nil
}

func (s *Service) CreateScenario(ctx context.Context, user model.AuthUser, scenario model.Scenario) (model.Scenario, error) {
	s.logger.DebugContext(ctx, "create scenario requested", "trace_id", trace.FromContext(ctx), "device_id", scenario.DeviceID, "trigger_id", scenario.TriggerID)
	if blank(scenario.DeviceID, scenario.TriggerID, scenario.State) {
		return model.Scenario{}, ErrBadRequest
	}
	device, err := s.repo.Device(ctx, scenario.DeviceID)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Scenario{}, ErrNotFound
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "load device before scenario create failed", "trace_id", trace.FromContext(ctx), "device_id", scenario.DeviceID, "error", err)
		return model.Scenario{}, err
	}
	if device.TenantID != user.TenantID {
		return model.Scenario{}, ErrForbidden
	}
	out, err := s.repo.CreateScenario(ctx, scenario)
	if err != nil {
		s.logger.ErrorContext(ctx, "create scenario failed", "trace_id", trace.FromContext(ctx), "device_id", scenario.DeviceID, "trigger_id", scenario.TriggerID, "error", err)
		return model.Scenario{}, err
	}
	s.logger.InfoContext(ctx, "scenario created", "trace_id", trace.FromContext(ctx), "scenario_id", out.ID, "device_id", out.DeviceID)
	return out, nil
}

func (s *Service) CreateTrigger(ctx context.Context, user model.AuthUser, trigger model.Trigger) (model.Trigger, error) {
	s.logger.DebugContext(ctx, "create trigger requested", "trace_id", trace.FromContext(ctx), "device_id", trigger.DeviceID, "type", trigger.Type)
	if blank(trigger.DeviceID, trigger.Type) {
		return model.Trigger{}, ErrBadRequest
	}
	device, err := s.repo.Device(ctx, trigger.DeviceID)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Trigger{}, ErrNotFound
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "load device before trigger create failed", "trace_id", trace.FromContext(ctx), "device_id", trigger.DeviceID, "error", err)
		return model.Trigger{}, err
	}
	if device.TenantID != user.TenantID {
		return model.Trigger{}, ErrForbidden
	}
	trigger, err = s.repo.CreateTrigger(ctx, trigger)
	if err != nil {
		s.logger.ErrorContext(ctx, "create trigger failed", "trace_id", trace.FromContext(ctx), "device_id", trigger.DeviceID, "error", err)
		return model.Trigger{}, err
	}
	event := model.TriggerUpdatedEvent{
		Trigger: model.TelemetryTrigger{
			TriggerID: trigger.TriggerID,
			Type:      trigger.Type,
			Value:     trigger.Value,
		},
	}
	if err := s.bus.PublishTriggerUpdated(ctx, event); err != nil {
		s.logger.ErrorContext(ctx, "publish trigger updated failed", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID, "error", err)
		return model.Trigger{}, err
	}
	s.logger.InfoContext(ctx, "trigger created", "trace_id", trace.FromContext(ctx), "trigger_id", trigger.TriggerID, "device_id", trigger.DeviceID)
	return trigger, nil
}

func (s *Service) InternalTriggers(ctx context.Context) ([]model.TelemetryTrigger, error) {
	s.logger.DebugContext(ctx, "internal triggers requested", "trace_id", trace.FromContext(ctx))
	triggers, err := s.repo.ListTriggers(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "list internal triggers failed", "trace_id", trace.FromContext(ctx), "error", err)
		return nil, err
	}
	out := make([]model.TelemetryTrigger, 0, len(triggers))
	for _, trigger := range triggers {
		out = append(out, model.TelemetryTrigger{
			TriggerID: trigger.TriggerID,
			Type:      trigger.Type,
			Value:     trigger.Value,
		})
	}
	s.logger.InfoContext(ctx, "internal triggers listed", "trace_id", trace.FromContext(ctx), "count", len(out))
	return out, nil
}

func (s *Service) ApplyTriggerOccurred(ctx context.Context, event model.TriggerOccurredEvent) error {
	s.logger.DebugContext(ctx, "trigger occurred received", "trace_id", trace.FromContext(ctx), "trigger_id", event.TriggerID)
	if event.TriggerID == "" {
		return ErrBadRequest
	}
	if err := s.repo.ApplyTrigger(ctx, event.TriggerID); err != nil {
		s.logger.ErrorContext(ctx, "apply trigger failed", "trace_id", trace.FromContext(ctx), "trigger_id", event.TriggerID, "error", err)
		return err
	}
	s.logger.InfoContext(ctx, "trigger applied", "trace_id", trace.FromContext(ctx), "trigger_id", event.TriggerID)
	return nil
}

func blank(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return true
		}
	}
	return false
}

func validDevicePatch(patch map[string]any) bool {
	for key, value := range patch {
		switch key {
		case "tenantId", "type", "name", "state":
			if _, ok := value.(string); !ok {
				return false
			}
		case "status":
			if _, ok := value.(bool); !ok {
				return false
			}
		default:
			return false
		}
	}
	return true
}
