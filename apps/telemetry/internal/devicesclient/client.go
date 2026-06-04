package devicesclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"architecture-pro-warmhouse/apps/telemetry/internal/model"
	"architecture-pro-warmhouse/apps/telemetry/internal/trace"
)

type DevicesClient struct {
	url  string
	http *http.Client
}

func NewDevicesClient(url string) *DevicesClient {
	return &DevicesClient{url: url, http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *DevicesClient) GetTriggers(ctx context.Context) ([]model.Trigger, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("create triggers request: %w", err)
	}
	req.Header.Set(trace.Header, trace.FromContext(ctx))
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call devices triggers: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("devices triggers status %d", resp.StatusCode)
	}
	var out []model.Trigger
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode triggers: %w", err)
	}
	return out, nil
}
