package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"architecture-pro-warmhouse/apps/devices/internal/iamclient"
	"architecture-pro-warmhouse/apps/devices/internal/model"
	"architecture-pro-warmhouse/apps/devices/internal/service"
)

type userKey struct{}

type Handler struct {
	service *service.Service
	iam     *iamclient.Client
}

func NewHandler(svc *service.Service, iam *iamclient.Client) *Handler {
	return &Handler{service: svc, iam: iam}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /devices", h.auth(http.HandlerFunc(h.createDevice)))
	mux.Handle("GET /devices", h.auth(http.HandlerFunc(h.listDevices)))
	mux.Handle("PUT /devices/{id}", h.auth(http.HandlerFunc(h.updateDevice)))
	mux.Handle("PATCH /devices/{id}", h.auth(http.HandlerFunc(h.patchDevice)))
	mux.Handle("GET /scenarios", h.auth(http.HandlerFunc(h.listScenarios)))
	mux.Handle("POST /scenarios", h.auth(http.HandlerFunc(h.createScenario)))
	mux.Handle("POST /triggers", h.auth(http.HandlerFunc(h.createTrigger)))
	mux.HandleFunc("GET /internal/triggers", h.internalTriggers)
	return mux
}

func (h *Handler) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := h.iam.Validate(r.Context(), r.Header.Get("Authorization"))
		if err != nil {
			Error(w, http.StatusUnauthorized, "unauthorized", "invalid authorization")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

func (h *Handler) createDevice(w http.ResponseWriter, r *http.Request) {
	var req model.Device
	if decode(r, &req) != nil {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	out, err := h.service.CreateDevice(r.Context(), user(r), req)
	respond(w, out, err, http.StatusCreated)
}

func (h *Handler) listDevices(w http.ResponseWriter, r *http.Request) {
	out, err := h.service.ListDevices(r.Context(), user(r), r.URL.Query().Get("tenantId"))
	respond(w, out, err, http.StatusOK)
}

func (h *Handler) updateDevice(w http.ResponseWriter, r *http.Request) {
	var req model.Device
	if decode(r, &req) != nil {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	req.ID = r.PathValue("id")
	out, err := h.service.UpdateDevice(r.Context(), user(r), req)
	respond(w, out, err, http.StatusOK)
}

func (h *Handler) patchDevice(w http.ResponseWriter, r *http.Request) {
	var req map[string]any
	if decode(r, &req) != nil {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	out, err := h.service.PatchDevice(r.Context(), user(r), r.PathValue("id"), req)
	respond(w, out, err, http.StatusOK)
}

func (h *Handler) listScenarios(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := h.service.ListScenarios(r.Context(), user(r), q.Get("tenantId"), q.Get("deviceId"))
	respond(w, out, err, http.StatusOK)
}

func (h *Handler) createScenario(w http.ResponseWriter, r *http.Request) {
	var req model.Scenario
	if decode(r, &req) != nil {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	out, err := h.service.CreateScenario(r.Context(), user(r), req)
	respond(w, out, err, http.StatusCreated)
}

func (h *Handler) createTrigger(w http.ResponseWriter, r *http.Request) {
	var req model.Trigger
	if decode(r, &req) != nil {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	out, err := h.service.CreateTrigger(r.Context(), user(r), req)
	respond(w, out, err, http.StatusCreated)
}

func (h *Handler) internalTriggers(w http.ResponseWriter, r *http.Request) {
	out, err := h.service.InternalTriggers(r.Context())
	respond(w, out, err, http.StatusOK)
}

func respond(w http.ResponseWriter, value any, err error, success int) {
	switch {
	case err == nil:
		JSON(w, success, value)
	case errors.Is(err, service.ErrBadRequest):
		Error(w, http.StatusBadRequest, "bad_request", "bad request")
	case errors.Is(err, service.ErrForbidden):
		Error(w, http.StatusForbidden, "forbidden", "forbidden")
	case errors.Is(err, service.ErrNotFound):
		Error(w, http.StatusNotFound, "device_not_found", "device not found")
	default:
		Error(w, http.StatusInternalServerError, "internal_error", "internal error")
	}
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func user(r *http.Request) model.AuthUser {
	u, _ := r.Context().Value(userKey{}).(model.AuthUser)
	return u
}

func bearer(header string) string {
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}
