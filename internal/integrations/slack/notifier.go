package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
)

type Notifier struct {
	webhookURL string
	channel    string
	client     *http.Client
}

func NewNotifier(cfg config.SlackConfig) *Notifier {
	return &Notifier{
		webhookURL: strings.TrimSpace(cfg.WebhookURL),
		channel:    cfg.Channel,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (n *Notifier) Enabled() bool {
	return n.webhookURL != ""
}

func (n *Notifier) Notify(ctx context.Context, analysis domain.Analysis) error {
	if !n.Enabled() {
		return fmt.Errorf("slack webhook is not configured")
	}

	payload := map[string]interface{}{
		"channel": n.channel,
		"text": fmt.Sprintf(
			"*%s* [%s]\n%s\nReport ID: `%s`",
			analysis.Title,
			analysis.Severity,
			analysis.Summary,
			analysis.ID,
		),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("slack request failed with status %d", resp.StatusCode)
	}

	return nil
}
