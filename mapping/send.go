package mapping

import (
	"time"

	"gateway/domain"
	"gateway/dto"
)

// Notification maps an already validated CleanTrack request.
func Notification(r *dto.SendRequest, now time.Time) domain.Notification {
	return domain.Notification{
		ID: r.NotificationID, OrderID: r.OrderID, Event: domain.OrderEvent(r.Event),
		Recipient: r.Recipient, Text: r.Text, Status: domain.NotificationPending, CreatedAt: now,
	}
}

func WAHA(n domain.Notification, session string) dto.WAHARequest {
	return dto.WAHARequest{Session: session, ChatID: n.Recipient + "@c.us", Text: n.Text}
}

func GreenAPI(n domain.Notification) dto.GreenAPIRequest {
	return dto.GreenAPIRequest{ChatID: n.Recipient + "@c.us", Message: n.Text}
}

// SendResponse is CleanTrack's answer for n. messageID is empty when no provider accepted it.
func SendResponse(n domain.Notification, messageID string) *dto.SendResponse {
	return &dto.SendResponse{NotificationID: n.ID, Status: string(n.Status), MessageID: messageID}
}
