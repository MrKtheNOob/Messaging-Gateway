package repository

import (
	"context"
	"database/sql"

	"gateway/domain"
)

type NotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// Create inserts n. If a notification with the same ID already exists,
// nothing is written and the stored one is returned instead.
func (r *NotificationRepository) Create(ctx context.Context, n domain.Notification) (*domain.Notification, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO notifications (id, order_id, event, recipient, text, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		ON CONFLICT (id) DO NOTHING`,
		n.ID, n.OrderID, n.Event, n.Recipient, n.Text, n.Status, n.CreatedAt)
	if err != nil {
		return nil, err
	}
	if inserted, err := res.RowsAffected(); err != nil {
		return nil, err
	} else if inserted == 1 {
		return nil, nil
	}

	var existing domain.Notification
	err = r.db.QueryRowContext(ctx, `
		SELECT id, order_id, event, recipient, text, status, created_at
		FROM notifications WHERE id = $1`, n.ID).
		Scan(&existing.ID, &existing.OrderID, &existing.Event, &existing.Recipient,
			&existing.Text, &existing.Status, &existing.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &existing, nil
}

func (r *NotificationRepository) UpdateStatus(ctx context.Context, id string, status domain.NotificationStatus) error {
	return expectOne(r.db.ExecContext(ctx,
		`UPDATE notifications SET status = $2, updated_at = now() WHERE id = $1`, id, status))
}
