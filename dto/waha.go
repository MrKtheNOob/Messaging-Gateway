package dto

type WAHARequest struct {
	Session string `json:"session"`
	ChatID  string `json:"chatId"`
	Text    string `json:"text"`
}

type WAHAResponse struct {
	ID string `json:"id"`
}

// WAHASessionError is the session-state variant of HTTP 422 only.
type WAHASessionError struct {
	Error    string   `json:"error"`
	Session  string   `json:"session"`
	Status   string   `json:"status"`
	Expected []string `json:"expected"`
}
