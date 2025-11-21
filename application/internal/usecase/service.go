package usecase

import (
	"context"
	"time"

	"gitlab.com/minion-bank/application/internal/domain"
	"gitlab.com/minion-bank/application/internal/kafka"
	"gitlab.com/minion-bank/application/internal/repository"
	"gitlab.com/minion-bank/application/pkg/events"

	"github.com/google/uuid"
)

type ApplicationService struct {
	repo     *repository.ApplicationRepository
	producer *kafka.Producer
	topic    string
}

func NewApplicationService(repo *repository.ApplicationRepository, producer *kafka.Producer, topic string) *ApplicationService {
	return &ApplicationService{
		repo:     repo,
		producer: producer,
		topic:    topic,
	}
}

type CreateApplicationInput struct {
	ApplicantID     string  `json:"applicant_id"`
	Income          float64 `json:"income"`
	Expenses        float64 `json:"expenses"`
	AmountRequested float64 `json:"amount_requested"`
}

type CreateApplicationOutput struct {
	ID string `json:"id"`
}

func (s *ApplicationService) CreateApplication(ctx context.Context, in CreateApplicationInput) (CreateApplicationOutput, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	app := domain.Application{
		ID:              id,
		ApplicantID:     in.ApplicantID,
		Income:          in.Income,
		Expenses:        in.Expenses,
		AmountRequested: in.AmountRequested,
		CreatedAt:       now,
	}
	if err := s.repo.Insert(ctx, app); err != nil {
		return CreateApplicationOutput{}, err
	}
	ev := events.ApplicationCreated{
		EventID:         uuid.NewString(),
		ApplicationID:   app.ID,
		ApplicantID:     app.ApplicantID,
		Income:          app.Income,
		Expenses:        app.Expenses,
		AmountRequested: app.AmountRequested,
		OccurredAt:      now,
		SchemaVersion:   "1.0.0",
	}
	if err := s.producer.Publish(ctx, s.topic, []byte(app.ID), ev, map[string]string{
		"event_type": "applications.created",
		"version":    "1.0.0",
	}); err != nil {
		return CreateApplicationOutput{}, err
	}
	return CreateApplicationOutput{ID: id}, nil
}
