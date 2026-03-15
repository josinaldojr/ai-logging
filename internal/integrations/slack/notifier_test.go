package slack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
)

func TestNotifyPostsPayloadToWebhook(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	notifier := NewNotifier(config.SlackConfig{
		WebhookURL: server.URL,
		Channel:    "#ops",
	})

	err := notifier.Notify(context.Background(), domain.Analysis{
		ID:       "anl-1",
		Title:    "Checkout incident",
		Severity: domain.SeverityCritical,
		Summary:  "panic detected",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatalf("expected webhook to be called")
	}
}
