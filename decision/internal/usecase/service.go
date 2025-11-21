package usecase

import (
	"context"
	"time"

	"gitlab.com/minion-bank/decision/internal/kafka"
	"gitlab.com/minion-bank/decision/internal/repository"

	"github.com/google/uuid"
)

type DecisionService struct {
	repo     *repository.DecisionRepository
	producer *kafka.Producer
	topicOut string
}

func NewDecisionService(repo *repository.DecisionRepository, producer *kafka.Producer, topicOut string) *DecisionService {
	return &DecisionService{repo: repo, producer: producer, topicOut: topicOut}
}

type policySelectedPayload struct {
	ApplicationID string `json:"application_id"`
	PolicyCode    string `json:"policy_code"`
}

type decisionFinalized struct {
	EventID       string    `json:"event_id"`
	ApplicationID string    `json:"application_id"`
	Result        string    `json:"result"`
	Reason        string    `json:"reason"`
	OccurredAt    time.Time `json:"occurred_at"`
	SchemaVersion string    `json:"schema_version"`
}

func (s *DecisionService) HandlePolicySelected(ctx context.Context, payload []byte) error {
	var ev policySelectedPayload
	if err := kafka.DecodeJSON(payload, &ev); err != nil {
		return err
	}
	result := "approve"
	reason := "policy A"
	if ev.PolicyCode != "A" && ev.PolicyCode != "STD" {
		result = "decline"
		reason = "policy restrictive"
	}
	now := time.Now().UTC()
	if err := s.repo.InsertDecision(ctx, repository.Decision{
		ID:            uuid.NewString(),
		ApplicationID: ev.ApplicationID,
		Status:        result,
		Reason:        reason,
		DecidedAt:     now,
	}); err != nil {
		return err
	}
	out := decisionFinalized{
		EventID:       uuid.NewString(),
		ApplicationID: ev.ApplicationID,
		Result:        result,
		Reason:        reason,
		OccurredAt:    now,
		SchemaVersion: "1.0.0",
	}
	return s.producer.Publish(ctx, s.topicOut, []byte(ev.ApplicationID), out, map[string]string{
		"event_type": "decision.finalized",
		"version":    "1.0.0",
		"event_id":   out.EventID,
	})
}


