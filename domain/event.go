package domain

import "time"

// Event can arrive before an attempt is matched, or concern a session alone.
type Event struct {
	ID              string
	Provider        Provider
	ProviderAccount string
	ProviderEventID string
	MessageID       string
	AttemptID       string
	Kind            string
	Status          string
	OccurredAt      time.Time
	ReceivedAt      time.Time
}
