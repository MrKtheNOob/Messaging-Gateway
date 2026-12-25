package repository

import (
	"context"
	"database/sql"

	"gateway/domain"
)

type EventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

// Create stores a webhook event. It returns false, and writes nothing, when
// the provider already sent an event with the same ProviderEventID.
func (r *EventRepository) Create(ctx context.Context, e *domain.Event) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO events (id, provider, provider_account, provider_event_id, message_id, attempt_id, kind, status, occurred_at, received_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''), $7, NULLIF($8, ''), $9, $10)
		ON CONFLICT (provider, provider_event_id) DO NOTHING`,
		e.ID, e.Provider, e.ProviderAccount, e.ProviderEventID, e.MessageID, e.AttemptID,
		e.Kind, e.Status, e.OccurredAt, e.ReceivedAt)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
