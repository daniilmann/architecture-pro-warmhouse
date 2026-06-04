package iamclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"architecture-pro-warmhouse/apps/devices/internal/model"
	"architecture-pro-warmhouse/apps/devices/internal/trace"
)

type Client struct {
	url  string
	http *http.Client
}

func New(url string) *Client {
	return &Client{url: url, http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *Client) Validate(ctx context.Context, authorization string) (model.AuthUser, error) {
	if strings.TrimSpace(authorization) == "" {
		return model.AuthUser{}, errors.New("missing authorization")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, nil)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("create validate request: %w", err)
	}
	req.Header.Set("Authorization", authorization)
	req.Header.Set(trace.Header, trace.FromContext(ctx))
	resp, err := c.http.Do(req)
	if err != nil {
		return model.AuthUser{}, fmt.Errorf("call iam validate: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.AuthUser{}, fmt.Errorf("iam validate status %d", resp.StatusCode)
	}
	var body struct {
		Valid    bool   `json:"valid"`
		UserID   string `json:"userId"`
		TenantID string `json:"tenantId"`
		Email    string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return model.AuthUser{}, fmt.Errorf("decode iam validate: %w", err)
	}
	if !body.Valid {
		return model.AuthUser{}, errors.New("invalid token")
	}
	return model.AuthUser{UserID: body.UserID, TenantID: body.TenantID, Email: body.Email}, nil
}
