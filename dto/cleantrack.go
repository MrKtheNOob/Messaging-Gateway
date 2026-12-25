package dto

// SendRequest is one business notification, including all provider attempts.
type SendRequest struct {
	NotificationID string `json:"notificationId"`
	OrderID        int64  `json:"orderId"`
	Event          string `json:"event"`
	Recipient      string `json:"recipient"`
	Text           string `json:"text"`
}

// SendResponse uses CleanTrack's MessageResult fields plus the stable request ID.
type SendResponse struct {
	NotificationID string `json:"notificationId"`
	Status         string `json:"status"`
	MessageID      string `json:"messageId,omitempty"`
}
