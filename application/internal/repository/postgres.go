package repository

import (
	"context"
	"errors"
	"time"

	"gitlab.com/minion-bank/application/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ApplicationRepository struct {
	db *pgxpool.Pool
}

func NewApplicationRepository(db *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

func (r *ApplicationRepository) Insert(ctx context.Context, a domain.Application) error {
	const q = `
		insert into applications (id, applicant_id, income, expenses, amount_requested, created_at)
		values ($1,$2,$3,$4,$5,$6)
	`
	_, err := r.db.Exec(ctx, q, a.ID, a.ApplicantID, a.Income, a.Expenses, a.AmountRequested, a.CreatedAt.UTC())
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
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *ProcessedMessagesRepository) MarkProcessed(ctx context.Context, messageID, topic string) error {
	const q = `
		insert into processed_messages (message_id, topic, processed_at)
		values ($1,$2, now() at time zone 'utc')
		on conflict (message_id) do nothing
	`
	_, err := r.db.Exec(ctx, q, messageID, topic)
	return err
}

func WaitForDB(ctx context.Context, pool *pgxpool.Pool, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		if err := pool.Ping(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}


