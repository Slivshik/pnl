package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/litexray/panel/internal/model"

	"gorm.io/gorm"
)

type WebhookService struct {
	db *gorm.DB
	client *http.Client
}

func NewWebhookService(db *gorm.DB) *WebhookService {
	return &WebhookService{
		db: db,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *WebhookService) Trigger(event string, data interface{}) error {
	// Get active webhooks for this event
	var webhooks []model.Webhook
	if err := s.db.Where("is_active = ?", true).Find(&webhooks).Error; err != nil {
		return err
	}

	for _, webhook := range webhooks {
		// Check if webhook is configured for this event
		eventFound := false
		for _, e := range webhook.Events {
			if e == event || e == "*" {
				eventFound = true
				break
			}
		}
		if !eventFound {
			continue
		}

		// Send webhook asynchronously
		go s.sendWebhook(webhook, event, data)
	}

	return nil
}

func (s *WebhookService) sendWebhook(webhook model.Webhook, event string, data interface{}) {
	payload := map[string]interface{}{
		"event":      event,
		"timestamp":  time.Now().Unix(),
		"data":       data,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return
	}

	req, err := http.NewRequest("POST", webhook.URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", s.generateSignature(webhook.Secret, jsonData))

	resp, err := s.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
}

func (s *WebhookService) generateSignature(secret string, data []byte) string {
	// Simple HMAC signature (would need crypto/hmac import for full implementation)
	return secret // Placeholder
}

func (s *WebhookService) Create(webhook *model.Webhook) error {
	return s.db.Create(webhook).Error
}

func (s *WebhookService) List() ([]model.Webhook, error) {
	var webhooks []model.Webhook
	err := s.db.Find(&webhooks).Error
	return webhooks, err
}

func (s *WebhookService) Update(webhook *model.Webhook) error {
	return s.db.Save(webhook).Error
}

func (s *WebhookService) Delete(id uint) error {
	return s.db.Delete(&model.Webhook{}, id).Error
}
