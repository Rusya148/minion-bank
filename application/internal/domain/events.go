package domain

import "github.com/google/uuid"

type ApplicationCreatedEvent struct {
	ID       uuid.UUID `json:"id"`
	Income   int64     `json:"income"`
	Expenses int64     `json:"expenses"`
}


