package controllers

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"

	"gateway/domain"
	"gateway/dto"
	"gateway/mapping"
	"gateway/services"
)

const maxBodyBytes = 64 << 10 // 64 KiB: far more than one text message needs

var recipientPattern = regexp.MustCompile(`^[1-9][0-9]{8,14}$`)

type SendController struct {
	service *services.MessageService
	apiKey  string
}

func NewSendController(service *services.MessageService, apiKey string) *SendController {
	return &SendController{service: service, apiKey: apiKey}
}

// Send handles POST /api/v1/messages.
func (c *SendController) Send(w http.ResponseWriter, r *http.Request) {
	log.Printf("[gateway] received %s %s", r.Method, r.URL.Path)
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Api-Key")), []byte(c.apiKey)) != 1 {
		writeError(w, http.StatusUnauthorized, "invalid api key")
		return
	}

	var request dto.SendRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := validate(request); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	notification, messageID, err := c.service.Send(r.Context(), &request)
	switch {
	case errors.Is(err, services.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		// Details are in the service logs; provider errors may contain provider responses.
		writeError(w, http.StatusBadGateway, "message could not be sent")
		return
	}

	status := http.StatusOK
	if notification.Status == domain.NotificationFailed {
		// A retry of a notification that already failed: report it, do not send again.
		status = http.StatusBadGateway
	}
	log.Printf("[gateway] send response status=%d notificationId=%q outcome=%s", status, notification.ID, notification.Status)
	writeJSON(w, status, mapping.SendResponse(notification, messageID))
}

// validate applies the README rules before anything is stored or sent.
func validate(r dto.SendRequest) error {
	switch {
	case strings.TrimSpace(r.NotificationID) == "":
		return errors.New("notificationId is required")
	case r.OrderID <= 0:
		return errors.New("orderId must be positive")
	case domain.OrderEvent(r.Event) != domain.OrderCreated && domain.OrderEvent(r.Event) != domain.OrderReady:
		return errors.New("event must be order-created or order-ready")
	case !recipientPattern.MatchString(r.Recipient):
		return errors.New("recipient must be international digits, for example 221770000000")
	case strings.TrimSpace(r.Text) == "":
		return errors.New("text is required")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Println("Error writing response :", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	log.Printf("[gateway] send error status=%d reason=%q", status, message)
	writeJSON(w, status, map[string]string{"error": message})
}
