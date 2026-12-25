package dto

import "encoding/json"

// Decode Payload according to Event after verifying the raw webhook signature.
type WAHAWebhook struct {
	ID        string          `json:"id"`
	Timestamp int64           `json:"timestamp"` // Unix milliseconds
	Session   string          `json:"session"`
	Event     string          `json:"event"`
	Payload   json.RawMessage `json:"payload"`
}

type WAHAMessageAck struct {
	ID      string `json:"id"` // provider message ID
	FromMe  bool   `json:"fromMe"`
	Ack     *int   `json:"ack"` // zero is valid, nil means missing
	AckName string `json:"ackName"`
}

type WAHASessionStatus struct {
	Status string `json:"status"`
}
