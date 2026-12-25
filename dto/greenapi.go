package dto

type GreenAPIRequest struct {
	ChatID  string `json:"chatId"`
	Message string `json:"message"`
}

type GreenAPIResponse struct {
	IDMessage string `json:"idMessage"`
}
