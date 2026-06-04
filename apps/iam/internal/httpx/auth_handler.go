package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"architecture-pro-warmhouse/apps/iam/internal/service"
)

type AuthHandler struct {
	auth *service.Auth
}

func NewAuthHandler(auth *service.Auth) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/sign-in", h.signIn)
	mux.HandleFunc("POST /auth/login", h.login)
	mux.HandleFunc("POST /auth/refresh", h.refresh)
	mux.HandleFunc("POST /auth/logout", h.logout)
	mux.HandleFunc("POST /auth/validate", h.validate)
	return mux
}

func (h *AuthHandler) signIn(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if decode(r, &req) != nil {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	_, err := h.auth.SignIn(r.Context(), req.Email)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusCreated)
	case errors.Is(err, service.ErrUserExists):
		Error(w, http.StatusForbidden, "user_already_exists", "user already exists")
	case errors.Is(err, service.ErrBadRequest):
		Error(w, http.StatusBadRequest, "bad_request", "invalid email")
	default:
		Error(w, http.StatusInternalServerError, "internal_error", "internal error")
	}
}

func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if decode(r, &req) != nil || req.Email == "" || req.Password == "" {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	pair, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		Error(w, http.StatusUnauthorized, "invalid_credentials", "invalid credentials")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	JSON(w, http.StatusOK, pair)
}

func (h *AuthHandler) refresh(w http.ResponseWriter, r *http.Request) {
	pair, err := h.auth.Refresh(r.Context(), bearer(r.Header.Get("Authorization")))
	if errors.Is(err, service.ErrInvalidToken) {
		Error(w, http.StatusUnauthorized, "invalid_refresh_token", "invalid refresh token")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	JSON(w, http.StatusOK, pair)
}

func (h *AuthHandler) logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if decode(r, &req) != nil || req.AccessToken == "" || req.RefreshToken == "" {
		Error(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	err := h.auth.Logout(r.Context(), req.AccessToken, req.RefreshToken)
	if errors.Is(err, service.ErrInvalidToken) {
		Error(w, http.StatusUnauthorized, "invalid_token", "invalid token")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *AuthHandler) validate(w http.ResponseWriter, r *http.Request) {
	validation, err := h.auth.Validate(r.Context(), bearer(r.Header.Get("Authorization")))
	if errors.Is(err, service.ErrInvalidToken) {
		Error(w, http.StatusUnauthorized, "invalid_token", "invalid token")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal_error", "internal error")
		return
	}
	JSON(w, http.StatusOK, validation)
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func bearer(header string) string {
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}
