package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gateway/domain"
	"gateway/dto"
	"gateway/mapping"
	"gateway/repository"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const wahaSession = "myphone"

// ErrConflict means the notification ID was already used with different content (HTTP 409).
var ErrConflict = errors.New("notification id reused with different content")

type MessageService struct {
	client           *http.Client
	notificationRepo *repository.NotificationRepository
	attemptsRepo     *repository.AttemptRepository
}

func NewMessageService(notifications *repository.NotificationRepository, attempts *repository.AttemptRepository) *MessageService {
	return &MessageService{
		client:           &http.Client{Timeout: 15 * time.Second},
		notificationRepo: notifications,
		attemptsRepo:     attempts,
	}
}

// handleRetry answers a request whose notification ID is already stored.
// Same content: return the stored result without sending again. Different content: ErrConflict.
func (m *MessageService) handleRetry(ctx context.Context, n domain.Notification, existing *domain.Notification) (domain.Notification, string, error) {
	if !n.SameContent(*existing) {
		log.Println("Notification", n.ID, "already exists with different content")
		return domain.Notification{}, "", ErrConflict
	}
	messageID, err := m.attemptsRepo.AcceptedMessageID(ctx, existing.ID)
	if err != nil {
		log.Println("DB error reading attempts :", existing.ID, err)
		return domain.Notification{}, "", err
	}
	log.Println("Notification", existing.ID, "already exists, status :", existing.Status, "messageId :", messageID)
	return *existing, messageID, nil
}

// startAttempt stores an attempt before its provider call. If that fails, the
// call is not made (an untracked send could never be matched to its receipts)
// and the notification is marked failed.
func (m *MessageService) startAttempt(ctx context.Context, n *domain.Notification, a *domain.Attempt) error {
	if err := m.attemptsRepo.Create(ctx, a); err != nil {
		log.Println("DB error saving attempt, not sending :", a.Provider, n.ID, err)
		m.setNotificationStatus(ctx, n, domain.NotificationFailed)
		return err
	}
	return nil
}

// recordAttemptResult stores the outcome of a provider call. The call has
// already happened, so a DB error is logged and the flow goes on.
func (m *MessageService) recordAttemptResult(ctx context.Context, a *domain.Attempt) {
	if err := m.attemptsRepo.Update(ctx, a); err != nil {
		log.Println("DB error updating attempt :", a.ID, a.Status, a.MessageID, err)
	}
}

// setNotificationStatus updates n and the database. A DB error is logged only:
// the provider outcome is already decided and recorded on the attempt.
func (m *MessageService) setNotificationStatus(ctx context.Context, n *domain.Notification, status domain.NotificationStatus) {
	n.Status = status
	if err := m.notificationRepo.UpdateStatus(ctx, n.ID, status); err != nil {
		log.Println("DB error updating notification :", n.ID, status, err)
	}
	log.Println("Notification", n.ID, "status :", n.Status)
}

func logAttempt(msg string, a *domain.Attempt) {
	log.Println(msg, ": id :", a.ID, "notification :", a.NotificationID, "provider :", a.Provider,
		"account :", a.ProviderAccount, "status :", a.Status, "messageId :", a.MessageID, "error :", a.Error)
}

// sendWAHARequest returns the provider message ID.
func (m *MessageService) sendWAHARequest(ctx context.Context, notification domain.Notification) (string, error) {
	// convert domain model to waha payload
	baseUrl := os.Getenv("WAHA_BASE_URL")
	apiKey := os.Getenv("WAHA_API_KEY")
	requestData := mapping.WAHA(notification, wahaSession)
	payload, err := json.Marshal(requestData)
	if err != nil {
		log.Println("Error building json :", err)
		return "", err
	}
	log.Println("WAHA request : ", requestData)
	req, err := http.NewRequestWithContext(ctx, "POST", baseUrl+"/api/sendText", bytes.NewReader(payload))
	if err != nil {
		log.Println("Error building WAHA request :", err)
		return "", err
	}
	req.Header.Set("X-Api-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		log.Println("Error during WAHA request :", err)
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading WAHA response :", err)
		return "", err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Println("WAHA Error :", resp.StatusCode, string(body))
		return "", fmt.Errorf("WAHA Error (%d) : %s", resp.StatusCode, body)
	}

	var response dto.WAHAResponse
	if err := json.Unmarshal(body, &response); err != nil {
		log.Println("Error parsing json :", err)
		return "", err
	}
	if response.ID == "" {
		log.Println("WAHA response has no message id :", string(body))
		return "", errors.New("WAHA response has no message id")
	}
	log.Println("WAHA Request successful")
	log.Println("Request :", requestData)
	log.Println("Response :", response)
	return response.ID, nil
}

// sendGreenAPIRequest returns the provider message ID.
// The URL contains the API token: never log it or the raw transport error.
func (m *MessageService) sendGreenAPIRequest(ctx context.Context, notification domain.Notification) (string, error) {
	baseURL := os.Getenv("GREEN_API_URL")
	instanceID := os.Getenv("GREEN_API_INSTANCE_ID")
	apiToken := os.Getenv("GREEN_API_TOKEN")
	fullUrl := fmt.Sprintf("%s/waInstance%s/sendMessage/%s", baseURL, instanceID, apiToken)
	requestData := mapping.GreenAPI(notification)
	payload, err := json.Marshal(requestData)
	if err != nil {
		log.Println("Error building json :", err)
		return "", err
	}
	log.Println("GreenAPI request : ", requestData)

	req, err := http.NewRequestWithContext(ctx, "POST", fullUrl, bytes.NewReader(payload))
	if err != nil {
		log.Println("Error building GreenAPI request")
		return "", errors.New("could not build GreenAPI request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		log.Println("Error during GreenAPI request (transport failure)")
		return "", errors.New("GreenAPI transport failure")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading GreenAPI response :", err)
		return "", err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Println("GreenAPI Error :", resp.StatusCode, string(body))
		return "", fmt.Errorf("GreenAPI Error (%d) : %s", resp.StatusCode, body)
	}

	var response dto.GreenAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		log.Println("Error parsing json :", err)
		return "", err
	}
	if response.IDMessage == "" {
		log.Println("GreenAPI response has no message id :", string(body))
		return "", errors.New("GreenAPI response has no message id")
	}
	log.Println("GreenAPI Request successful")
	log.Println("Request :", requestData)
	log.Println("Response :", response)
	return response.IDMessage, nil
}

// Send tries WAHA first and falls back to Green API if WAHA fails.
// It returns the notification with its final status and the accepted provider
// message ID. On error the returned notification is the zero value.
// Every provider call gets its own attempt, stored in the database.
func (m *MessageService) Send(ctx context.Context, request *dto.SendRequest) (domain.Notification, string, error) {
	// A client disconnect must not cut a provider call in half and leave its outcome unknown.
	ctx = context.WithoutCancel(ctx)

	// convert from payload to Notification domain model
	notification := mapping.Notification(request, time.Now())
	existing, err := m.notificationRepo.Create(ctx, notification)
	if err != nil {
		log.Println("DB error saving notification :", notification.ID, err)
		return domain.Notification{}, "", err
	}
	if existing != nil {
		return m.handleRetry(ctx, notification, existing)
	}
	log.Println("Notification created :", notification.ID, "order :", notification.OrderID, "event :", notification.Event)

	// base case we send through WAHA
	wahaAttempt := domain.NewAttempt(notification.ID, domain.WAHA, wahaSession)
	if err := m.startAttempt(ctx, &notification, wahaAttempt); err != nil {
		return domain.Notification{}, "", err
	}
	logAttempt("WAHA attempt created", wahaAttempt)

	messageID, err := m.sendWAHARequest(ctx, notification)
	// this is intentional, not != nil
	if err == nil {
		wahaAttempt.MessageID = messageID
		wahaAttempt.Status = domain.AttemptAccepted
		m.recordAttemptResult(ctx, wahaAttempt)
		logAttempt("WAHA attempt accepted", wahaAttempt)
		m.setNotificationStatus(ctx, &notification, domain.NotificationQueued)
		return notification, messageID, nil
	}

	wahaAttempt.Status = domain.AttemptFailed
	wahaAttempt.Error = err.Error()
	m.recordAttemptResult(ctx, wahaAttempt)
	logAttempt("WAHA attempt failed", wahaAttempt)
	log.Println("Base case through WAHA failed , falling back to GreenAPI")

	greenAttempt := domain.NewAttempt(notification.ID, domain.GreenAPI, os.Getenv("GREEN_API_INSTANCE_ID"))
	if err := m.startAttempt(ctx, &notification, greenAttempt); err != nil {
		return domain.Notification{}, "", err
	}
	logAttempt("GreenAPI attempt created", greenAttempt)

	messageID, err = m.sendGreenAPIRequest(ctx, notification)
	if err != nil {
		greenAttempt.Status = domain.AttemptFailed
		greenAttempt.Error = err.Error()
		m.recordAttemptResult(ctx, greenAttempt)
		logAttempt("GreenAPI attempt failed", greenAttempt)
		log.Println("Fallback Error (ok this is serious) :", err)
		m.setNotificationStatus(ctx, &notification, domain.NotificationFailed)
		return domain.Notification{}, "", err
	}

	greenAttempt.MessageID = messageID
	greenAttempt.Status = domain.AttemptAccepted
	m.recordAttemptResult(ctx, greenAttempt)
	logAttempt("GreenAPI attempt accepted", greenAttempt)
	m.setNotificationStatus(ctx, &notification, domain.NotificationQueued)
	return notification, messageID, nil
}
