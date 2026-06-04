package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"architecture-pro-warmhouse/apps/iam/internal/model"
)

type Claims struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenantId"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
	TokenType string `json:"tokenType"`
	Subject   string `json:"sub"`
	ExpiresAt int64  `json:"exp"`
	IssuedAt  int64  `json:"iat"`
}

type Manager struct {
	secret []byte
}

func NewManager(secret string) *Manager {
	return &Manager{secret: []byte(secret)}
}

func (m *Manager) Issue(user model.User, ttl time.Duration, tokenType string) (string, time.Time, error) {
	expiresAt := time.Now().UTC().Add(ttl)
	claims := Claims{
		ID:        user.ID,
		TenantID:  user.TenantID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
		TokenType: tokenType,
		Subject:   user.ID,
		ExpiresAt: expiresAt.Unix(),
		IssuedAt:  time.Now().UTC().Unix(),
	}
	header, err := encodeJSON(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", time.Time{}, err
	}
	payload, err := encodeJSON(claims)
	if err != nil {
		return "", time.Time{}, err
	}
	signingInput := header + "." + payload
	return signingInput + "." + sign(signingInput, m.secret), expiresAt, nil
}

func (m *Manager) Validate(raw, tokenType string) (*Claims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token")
	}
	signingInput := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(sign(signingInput, m.secret))) {
		return nil, errors.New("invalid token signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode token payload: %w", err)
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("parse token claims: %w", err)
	}
	if claims.TokenType != tokenType {
		return nil, errors.New("invalid token type")
	}
	if claims.ExpiresAt <= time.Now().UTC().Unix() {
		return nil, errors.New("expired token")
	}
	return &claims, nil
}

func encodeJSON(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func sign(input string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
