package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PolicyRepository struct {
	db *pgxpool.Pool
}

func NewPolicyRepository(db *pgxpool.Pool) *PolicyRepository {
	return &PolicyRepository{db: db}
}

type SelectedPolicy struct {
	ID            string
	ApplicationID string
	PolicyCode    string
	SelectedAt    time.Time
}

func (r *PolicyRepository) InsertSelected(ctx context.Context, p SelectedPolicy) error {
	const q = `
		insert into policies (id, application_id, policy_code, selected_at)
		values ($1,$2,$3,$4)
	`
	_, err := r.db.Exec(ctx, q, p.ID, p.ApplicationID, p.PolicyCode, p.SelectedAt.UTC())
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


