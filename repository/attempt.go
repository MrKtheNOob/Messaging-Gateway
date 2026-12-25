package repository

import (
	"context"
	"database/sql"
	"errors"

	"gateway/domain"
)

type AttemptRepository struct {
	db *sql.DB
}

func NewAttemptRepository(db *sql.DB) *AttemptRepository {
	return &AttemptRepository{db: db}
}

func (r *AttemptRepository) Create(ctx context.Context, a *domain.Attempt) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO attempts (id, notification_id, provider, provider_account, message_id, status, error, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, NULLIF($7, ''), $8, $8)`,
		a.ID, a.NotificationID, a.Provider, a.ProviderAccount, a.MessageID, a.Status, a.Error, a.CreatedAt)
	return err
}

// Update saves the outcome of a provider call: status, message ID and error.
func (r *AttemptRepository) Update(ctx context.Context, a *domain.Attempt) error {
	return expectOne(r.db.ExecContext(ctx, `
		UPDATE attempts
		SET status = $2, message_id = NULLIF($3, ''), error = NULLIF($4, ''), updated_at = now()
		WHERE id = $1`,
		a.ID, a.Status, a.MessageID, a.Error))
}

// AcceptedMessageID returns the provider message ID of the notification's
// accepted attempt, or "" if no attempt was accepted.
func (r *AttemptRepository) AcceptedMessageID(ctx context.Context, notificationID string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, `
		SELECT message_id FROM attempts
		WHERE notification_id = $1 AND status = $2 AND message_id IS NOT NULL
		ORDER BY created_at DESC LIMIT 1`,
		notificationID, domain.AttemptAccepted).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}
