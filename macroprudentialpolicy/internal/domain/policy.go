package domain

import (
	"time"
	"github.com/google/uuid"
)

type LeverageCalculatedEvent struct {
	ApplicationID uuid.UUID `json:"application_id"`
	PDNPercent    float64   `json:"pdn_percent"`
}

type Policy struct {
	ID        uuid.UUID
	AppID     uuid.UUID
	Formula   string
	CreatedAt time.Time
}

type PolicySelectedEvent struct {
	ApplicationID uuid.UUID `json:"application_id"`
	Formula       string    `json:"formula"`
}


