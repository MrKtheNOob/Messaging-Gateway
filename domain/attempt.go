package domain

import (
	"crypto/rand"
	"time"
)

type Provider string

const (
	WAHA     Provider = "waha"
	GreenAPI Provider = "green-api"
)

type AttemptStatus string

const (
	AttemptStarted  AttemptStatus = "started"
	AttemptAccepted AttemptStatus = "accepted"
	AttemptFailed   AttemptStatus = "failed"
	AttemptUnknown  AttemptStatus = "unknown"
)

// Attempt records one provider call. A fallback gets its own attempt.
type Attempt struct {
	ID              string
	NotificationID  string
	Provider        Provider
	ProviderAccount string
	MessageID       string
	Status          AttemptStatus
	Error           string
	CreatedAt       time.Time
}

func NewAttempt(notificationID string, provider Provider, account string) *Attempt {
	return &Attempt{
		ID:              rand.Text(),
		NotificationID:  notificationID,
		Provider:        provider,
		ProviderAccount: account,
		Status:          AttemptStarted, // pending: the provider has not answered yet
		CreatedAt:       time.Now(),
	}
}
