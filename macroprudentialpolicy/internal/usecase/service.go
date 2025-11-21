package usecase

import (
	"context"
	"time"

	"gitlab.com/minion-bank/macroprudentialpolicy/internal/kafka"
	"gitlab.com/minion-bank/macroprudentialpolicy/internal/repository"
	"gitlab.com/minion-bank/macroprudentialpolicy/pkg/events"

	"github.com/google/uuid"
)

type PolicyService struct {
	repo     *repository.PolicyRepository
	producer *kafka.Producer
	topicOut string
}

func NewPolicyService(repo *repository.PolicyRepository, producer *kafka.Producer, topicOut string) *PolicyService {
	return &PolicyService{repo: repo, producer: producer, topicOut: topicOut}
}

func (s *PolicyService) HandleLeverageCalculated(ctx context.Context, payload []byte) error {
	var ev events.LeverageCalculated
	if err := kafka.DecodeJSON(payload, &ev); err != nil {
		return err
	}
	// Simple policy selection based on PDN thresholds (example)
	policy := "STD"
	if ev.PDN > 60 {
		policy = "DECLINE"
	} else if ev.PDN > 40 {
		policy = "REDUCED_LIMIT"
	}
	now := time.Now().UTC()
	if err := s.repo.InsertSelected(ctx, repository.SelectedPolicy{
		ID:            uuid.NewString(),
		ApplicationID: ev.ApplicationID,
		PolicyCode:    policy,
		SelectedAt:    now,
	}); err != nil {
		return err
	}
	out := events.PolicySelected{
		EventID:       uuid.NewString(),
		ApplicationID: ev.ApplicationID,
		PolicyCode:    policy,
		OccurredAt:    now,
		SchemaVersion: "1.0.0",
	}
	return s.producer.Publish(ctx, s.topicOut, []byte(ev.ApplicationID), out, map[string]string{
		"event_type": "macroprudential.policy.selected",
		"version":    "1.0.0",
		"event_id":   out.EventID,
	})
}


