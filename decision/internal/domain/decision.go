package domain

import (
	"time"
	"github.com/google/uuid"
)

type PolicySelectedEvent struct {
	ApplicationID uuid.UUID `json:"application_id"`
	Formula       string    `json:"formula"`
}

type Decision struct {
	ID        uuid.UUID
	AppID     uuid.UUID
	Result    string
	Reason    string
	CreatedAt time.Time
}

type DecisionFinalizedEvent struct {
	ApplicationID uuid.UUID `json:"application_id"`
	Result        string    `json:"result"`
	Reason        string    `json:"reason"`
}


