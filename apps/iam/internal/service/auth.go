package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	tokenjwt "architecture-pro-warmhouse/apps/iam/internal/jwt"
	"architecture-pro-warmhouse/apps/iam/internal/model"
	"architecture-pro-warmhouse/apps/iam/internal/repository"
	"architecture-pro-warmhouse/apps/iam/internal/trace"
)

var (
	ErrBadRequest         = errors.New("bad request")
	ErrUserExists         = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
)

const defaultPassword = "123"

type MailProvider interface {
	SendPassword(ctx context.Context, email, password string) error
}

type Auth struct {
	users         *repository.Users
	tokens        *tokenjwt.Manager
	mail          MailProvider
	logger        *slog.Logger
	defaultTenant string
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expiresIn"`
}

type Validation struct {
	Valid     bool   `json:"valid"`
	UserID    string `json:"userId"`
	TenantID  string `json:"tenantId"`
	Email     string `json:"email"`
	ExpiresAt string `json:"expiresAt"`
}

func NewAuth(users *repository.Users, tokens *tokenjwt.Manager, defaultTenant string, accessTTL, refreshTTL time.Duration, mailProvider MailProvider, logger *slog.Logger) *Auth {
	if logger == nil {
		logger = slog.Default()
	}
	return &Auth{users: users, tokens: tokens, mail: mailProvider, logger: logger, defaultTenant: defaultTenant, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (a *Auth) SignIn(ctx context.Context, email string) (model.User, error) {
	a.logger.DebugContext(ctx, "sign in requested", "trace_id", trace.FromContext(ctx), "email", email)
	email = normalizeEmail(email)
	if !validEmail(email) {
		return model.User{}, ErrBadRequest
	}
	if _, err := a.users.ByEmail(ctx, email); err == nil {
		return model.User{}, ErrUserExists
	} else if !errors.Is(err, repository.ErrNotFound) {
		a.logger.ErrorContext(ctx, "load user before sign in failed", "trace_id", trace.FromContext(ctx), "email", email, "error", err)
		return model.User{}, err
	}
	hash, err := hashPassword(defaultPassword)
	if err != nil {
		a.logger.ErrorContext(ctx, "password hash failed", "trace_id", trace.FromContext(ctx), "email", email, "error", err)
		return model.User{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := a.users.Create(ctx, a.defaultTenant, email, hash)
	if err != nil {
		a.logger.ErrorContext(ctx, "create user failed", "trace_id", trace.FromContext(ctx), "email", email, "error", err)
		return model.User{}, err
	}
	if a.mail != nil {
		if err := a.mail.SendPassword(ctx, email, defaultPassword); err != nil {
			a.logger.ErrorContext(ctx, "send password failed", "trace_id", trace.FromContext(ctx), "email", email, "error", err)
			return model.User{}, err
		}
	}
	a.logger.InfoContext(ctx, "user registered", "trace_id", trace.FromContext(ctx), "user_id", user.ID, "tenant_id", user.TenantID)
	return user, nil
}

func (a *Auth) Login(ctx context.Context, email, password string) (TokenPair, error) {
	a.logger.DebugContext(ctx, "login requested", "trace_id", trace.FromContext(ctx), "email", email)
	u, err := a.users.ByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, repository.ErrNotFound) {
		return TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		a.logger.ErrorContext(ctx, "load user for login failed", "trace_id", trace.FromContext(ctx), "email", email, "error", err)
		return TokenPair{}, err
	}
	if !checkPassword(u.PasswordHash, password) {
		return TokenPair{}, ErrInvalidCredentials
	}
	pair, err := a.issue(u)
	if err != nil {
		a.logger.ErrorContext(ctx, "issue login tokens failed", "trace_id", trace.FromContext(ctx), "user_id", u.ID, "error", err)
		return TokenPair{}, err
	}
	a.logger.InfoContext(ctx, "user logged in", "trace_id", trace.FromContext(ctx), "user_id", u.ID, "tenant_id", u.TenantID)
	return pair, nil
}

func (a *Auth) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	a.logger.DebugContext(ctx, "refresh requested", "trace_id", trace.FromContext(ctx))
	claims, err := a.tokens.Validate(refreshToken, "refresh")
	if err != nil {
		return TokenPair{}, ErrInvalidToken
	}
	u, err := a.users.ByEmail(ctx, claims.Email)
	if err != nil {
		a.logger.ErrorContext(ctx, "load user for refresh failed", "trace_id", trace.FromContext(ctx), "email", claims.Email, "error", err)
		return TokenPair{}, err
	}
	pair, err := a.issue(u)
	if err != nil {
		a.logger.ErrorContext(ctx, "issue refreshed tokens failed", "trace_id", trace.FromContext(ctx), "user_id", u.ID, "error", err)
		return TokenPair{}, err
	}
	a.logger.InfoContext(ctx, "tokens refreshed", "trace_id", trace.FromContext(ctx), "user_id", u.ID)
	return pair, nil
}

func (a *Auth) Validate(ctx context.Context, accessToken string) (Validation, error) {
	a.logger.DebugContext(ctx, "jwt validation requested", "trace_id", trace.FromContext(ctx))
	claims, err := a.tokens.Validate(accessToken, "access")
	if err != nil {
		return Validation{}, ErrInvalidToken
	}
	expiresAt := ""
	if claims.ExpiresAt > 0 {
		expiresAt = time.Unix(claims.ExpiresAt, 0).UTC().Format(time.RFC3339)
	}
	validation := Validation{Valid: true, UserID: claims.ID, TenantID: claims.TenantID, Email: claims.Email, ExpiresAt: expiresAt}
	a.logger.InfoContext(ctx, "jwt validated", "trace_id", trace.FromContext(ctx), "user_id", validation.UserID, "tenant_id", validation.TenantID)
	return validation, nil
}

func (a *Auth) Logout(ctx context.Context, accessToken, refreshToken string) error {
	a.logger.DebugContext(ctx, "logout requested", "trace_id", trace.FromContext(ctx))
	if _, err := a.tokens.Validate(accessToken, "access"); err != nil {
		return ErrInvalidToken
	}
	if _, err := a.tokens.Validate(refreshToken, "refresh"); err != nil {
		return ErrInvalidToken
	}
	a.logger.InfoContext(ctx, "logout accepted", "trace_id", trace.FromContext(ctx))
	return nil
}

func (a *Auth) issue(u model.User) (TokenPair, error) {
	access, _, err := a.tokens.Issue(u, a.accessTTL, "access")
	if err != nil {
		return TokenPair{}, err
	}
	refresh, _, err := a.tokens.Issue(u, a.refreshTTL, "refresh")
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(a.accessTTL.Seconds())}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil && strings.Contains(email, "@")
}

func hashPassword(password string) (string, error) {
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return "", err
	}
	sum := sha256.Sum256(append(salt[:], []byte(password)...))
	return base64.RawStdEncoding.EncodeToString(salt[:]) + ":" + base64.RawStdEncoding.EncodeToString(sum[:]), nil
}

func checkPassword(stored, password string) bool {
	parts := strings.Split(stored, ":")
	if len(parts) != 2 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	got := sha256.Sum256(append(salt, []byte(password)...))
	return string(want) == string(got[:])
}
