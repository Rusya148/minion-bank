package domain

import "time"

type Application struct {
	ID               string
	ApplicantID      string
	Income           float64
	Expenses         float64
	AmountRequested  float64
	CreatedAt        time.Time
}


