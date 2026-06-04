package model

import "time"

type AuthUser struct {
	UserID   string `json:"userId"`
	TenantID string `json:"tenantId"`
	Email    string `json:"email"`
}

type Device struct {
	ID       string `json:"id"`
	TenantID string `json:"tenantId"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Status   bool   `json:"status"`
	State    string `json:"state"`
}

type Trigger struct {
	ID        string  `json:"id,omitempty"`
	TriggerID string  `json:"triggerID,omitempty"`
	DeviceID  string  `json:"deviceID"`
	Type      string  `json:"type"`
	Value     float64 `json:"value"`
}

type TelemetryTrigger struct {
	TriggerID string  `json:"triggerID"`
	Type      string  `json:"type"`
	Value     float64 `json:"value"`
}

type Scenario struct {
	ID        string `json:"id"`
	DeviceID  string `json:"deviceId"`
	TriggerID string `json:"triggerId"`
	State     string `json:"state"`
	Status    bool   `json:"status"`
}

type TriggerUpdatedEvent struct {
	Trigger TelemetryTrigger `json:"trigger"`
}

type TriggerOccurredEvent struct {
	TriggerID  string    `json:"triggerID"`
	OccurredAt time.Time `json:"occurredAt"`
}
