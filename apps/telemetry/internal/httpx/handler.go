package httpx

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"architecture-pro-warmhouse/apps/telemetry/internal/service"
)

type TelemetryController struct {
	service *service.TelemetryService
}

func NewTelemetryController(svc *service.TelemetryService) *TelemetryController {
	return &TelemetryController{service: svc}
}

func (h *TelemetryController) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /telemetry/{deviceId}/{value}", h.postTelemetry)
	return mux
}

func (h *TelemetryController) PostTelemetry(ctx context.Context, deviceID string, value float32) error {
	return h.service.Save(ctx, deviceID, value)
}

func (h *TelemetryController) postTelemetry(w http.ResponseWriter, r *http.Request) {
	value, err := strconv.ParseFloat(r.PathValue("value"), 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "bad_value", "invalid telemetry value")
		return
	}
	err = h.PostTelemetry(r.Context(), r.PathValue("deviceId"), float32(value))
	if errors.Is(err, service.ErrBadValue) {
		Error(w, http.StatusBadRequest, "bad_value", "invalid telemetry value")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	w.WriteHeader(http.StatusCreated)
}
