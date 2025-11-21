package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DecisionRepository struct {
	db *pgxpool.Pool
}

func NewDecisionRepository(db *pgxpool.Pool) *DecisionRepository {
	return &DecisionRepository{db: db}
}

type Decision struct {
	ID            string
	ApplicationID string
	Status        string
	Reason        string
	DecidedAt     time.Time
}

func (r *DecisionRepository) InsertDecision(ctx context.Context, d Decision) error {
	const q = `
		insert into decisions (id, application_id, status, reason, decided_at)
		values ($1,$2,$3,$4,$5)
	`
	_, err := r.db.Exec(ctx, q, d.ID, d.ApplicationID, d.Status, d.Reason, d.DecidedAt.UTC())
	return err
}

type ProcessedMessagesRepository struct {
	db *pgxpool.Pool
}

func NewProcessedMessagesRepository(db *pgxpool.Pool) *ProcessedMessagesRepository {
	return &ProcessedMessagesRepository{db: db}
}

func (r *ProcessedMessagesRepository) WasProcessed(ctx context.Context, messageID string) (bool, error) {
	const q = `select 1 from processed_messages where message_id = $1`
	var x int
	err := r.db.QueryRow(ctx, q, messageID).Scan(&x)
	if err != nil {
		return false, nil
	}
	return true, nil
}

func (r *ProcessedMessagesRepository) MarkProcessed(ctx context.Context, messageID string) error {
	const q = `
		insert into processed_messages (message_id, processed_at)
		values ($1, now() at time zone 'utc')
		on conflict (message_id) do nothing
	`
	_, err := r.db.Exec(ctx, q, messageID)
	return err
}
