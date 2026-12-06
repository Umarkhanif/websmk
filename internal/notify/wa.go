package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// ErrNotConfigured is returned in production when no WhatsApp webhook is set.
var ErrNotConfigured = errors.New("webhook WhatsApp belum dikonfigurasi")

// WAClient posts one message to the configured gateway. In development an empty
// URL is a no-op so the flow can be exercised without sending.
type WAClient struct {
	URL   string
	Token string
	Env   string
}

func (c WAClient) Send(ctx context.Context, phone, message string) error {
	if c.URL == "" {
		if c.Env == "production" {
			return ErrNotConfigured
		}
		return nil
	}
	payload, err := json.Marshal(map[string]string{"to": phone, "message": message})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("webhook WhatsApp: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("webhook WhatsApp: status %d", response.StatusCode)
	}
	return nil
}
