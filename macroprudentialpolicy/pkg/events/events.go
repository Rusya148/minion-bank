package events

import "time"

type LeverageCalculated struct {
	EventID       string    `json:"event_id"`
	ApplicationID string    `json:"application_id"`
	PDN           float64   `json:"pdn"`
	OccurredAt    time.Time `json:"occurred_at"`
	SchemaVersion string    `json:"schema_version"`
}

type PolicySelected struct {
	EventID       string    `json:"event_id"`
	ApplicationID string    `json:"application_id"`
	PolicyCode    string    `json:"policy_code"`
	OccurredAt    time.Time `json:"occurred_at"`
	SchemaVersion string    `json:"schema_version"`
}


