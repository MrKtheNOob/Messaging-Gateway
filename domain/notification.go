package domain

import "time"

type OrderEvent string

const (
	OrderCreated OrderEvent = "order-created"
	OrderReady   OrderEvent = "order-ready"
)

type NotificationStatus string

const (
	NotificationPending   NotificationStatus = "pending"
	NotificationQueued    NotificationStatus = "queued"
	NotificationDelivered NotificationStatus = "delivered"
	NotificationRead      NotificationStatus = "read"
	NotificationFailed    NotificationStatus = "failed"
	NotificationUnknown   NotificationStatus = "unknown"
)

type Notification struct {
	ID        string
	OrderID   int64
	Event     OrderEvent
	Recipient string
	Text      string
	Status    NotificationStatus
	CreatedAt time.Time
}

// SameContent reports whether o asks for the same message as n.
// Status and timestamps are ignored.
func (n Notification) SameContent(o Notification) bool {
	return n.OrderID == o.OrderID && n.Event == o.Event && n.Recipient == o.Recipient && n.Text == o.Text
}
