package model

import "time"

type DeviceValue struct {
	DeviceID   string    `json:"deviceId"`
	Value      float32   `json:"value"`
	OccurredAt time.Time `json:"occurredAt"`
}

type Trigger struct {
	TriggerID string  `json:"triggerID"`
	Type      string  `json:"type"`
	Value     float32 `json:"value"`
}

type TriggerUpdated struct {
	Trigger Trigger `json:"trigger"`
}

type TriggerOccurred struct {
	TriggerID  string    `json:"triggerID"`
	OccurredAt time.Time `json:"occurredAt"`
}
