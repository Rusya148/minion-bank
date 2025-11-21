package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LeverageRepository struct {
	db *pgxpool.Pool
}

func NewLeverageRepository(db *pgxpool.Pool) *LeverageRepository {
	return &LeverageRepository{db: db}
}

type LeverageResult struct {
	ID            string
	ApplicationID string
	Income        float64
	Expenses      float64
	PDNPercent    float64
	CreatedAt     time.Time
}

func (r *LeverageRepository) InsertResult(ctx context.Context, res LeverageResult) error {
	const q = `
		insert into leverages (id, app_id, income, expenses, pdn_percent, created_at)
		values ($1,$2,$3,$4,$5,$6)
	`
	_, err := r.db.Exec(ctx, q, res.ID, res.ApplicationID, res.Income, res.Expenses, res.PDNPercent, res.CreatedAt.UTC())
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


