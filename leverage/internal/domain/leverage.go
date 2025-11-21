package domain

import (
	"time"

	"github.com/google/uuid"
)

type Leverage struct {
	ID         uuid.UUID
	AppID      uuid.UUID
	Income     int64
	Expenses   int64
	PDNPercent float64
	CreatedAt  time.Time
}

type ApplicationCreatedEvent struct {
	ID       uuid.UUID `json:"id"`
	Income   int64     `json:"income"`
	Expenses int64     `json:"expenses"`
}

type LeverageCalculatedEvent struct {
	ApplicationID uuid.UUID `json:"application_id"`
	PDNPercent    float64   `json:"pdn_percent"`
}


