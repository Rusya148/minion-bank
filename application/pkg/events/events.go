package events

import "time"

type ApplicationCreated struct {
	EventID         string    `json:"event_id"`
	ApplicationID   string    `json:"application_id"`
	ApplicantID     string    `json:"applicant_id"`
	Income          float64   `json:"income"`
	Expenses        float64   `json:"expenses"`
	AmountRequested float64   `json:"amount_requested"`
	OccurredAt      time.Time `json:"occurred_at"`
	SchemaVersion   string    `json:"schema_version"`
}


