package usecase

import (
	"context"
	"time"

	"gitlab.com/minion-bank/leverage/internal/kafka"
	"gitlab.com/minion-bank/leverage/internal/repository"
	"gitlab.com/minion-bank/leverage/pkg/events"

	"github.com/google/uuid"
)

type LeverageService struct {
	repo     *repository.LeverageRepository
	producer *kafka.Producer
	topicOut string
}

func NewLeverageService(repo *repository.LeverageRepository, producer *kafka.Producer, topicOut string) *LeverageService {
	return &LeverageService{repo: repo, producer: producer, topicOut: topicOut}
}

func (s *LeverageService) HandleApplicationCreated(ctx context.Context, payload []byte) error {
	var ev events.ApplicationCreated
	if err := kafka.DecodeJSON(payload, &ev); err != nil {
		return err
	}
	var pdn float64
	if ev.Income == 0 {
		pdn = 100
	} else {
		pdn = (ev.Expenses / ev.Income) * 100.0
	}
	now := time.Now().UTC()
	if err := s.repo.InsertResult(ctx, repository.LeverageResult{
		ID:            uuid.NewString(),
		ApplicationID: ev.ApplicationID,
		Income:        ev.Income,
		Expenses:      ev.Expenses,
		PDNPercent:    pdn,
		CreatedAt:     now,
	}); err != nil {
		return err
	}
	out := events.LeverageCalculated{
		EventID:       uuid.NewString(),
		ApplicationID: ev.ApplicationID,
		PDN:           pdn,
		OccurredAt:    now,
		SchemaVersion: "1.0.0",
	}
	return s.producer.Publish(ctx, s.topicOut, []byte(ev.ApplicationID), out, map[string]string{
		"event_type": "leverage.calculated",
		"version":    "1.0.0",
		"event_id":   out.EventID,
	})
}


