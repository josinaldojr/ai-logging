package web

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/josinaldojr/ai-logging/internal/analysis"
	"github.com/josinaldojr/ai-logging/internal/app"
	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
	"github.com/josinaldojr/ai-logging/internal/integrations/slack"
	"github.com/josinaldojr/ai-logging/internal/observability"
)

type fakeAI struct{}

func (fakeAI) Name() string { return "fake" }

func (fakeAI) GenerateSummary(_ context.Context, _ string) (string, error) {
	return "generated summary", nil
}

func (fakeAI) EmbedDocuments(_ context.Context, texts []string) ([][]float32, error) {
	vectors := make([][]float32, 0, len(texts))
	for range texts {
		vectors = append(vectors, []float32{1, 0, 0})
	}

	return vectors, nil
}

func (fakeAI) EmbedQuery(_ context.Context, _ string) ([]float32, error) {
	return []float32{1, 0, 0}, nil
}

type fakeVectorStore struct{}

func (fakeVectorStore) IndexChunks(_ context.Context, _ []domain.Chunk, _ [][]float32) error {
	return nil
}

func (fakeVectorStore) Search(_ context.Context, _ []float32, _ int) ([]domain.Chunk, error) {
	return nil, nil
}

func TestHandleAnalyzeAcceptsMultipartUploads(t *testing.T) {
	tempDir := t.TempDir()
	service := app.NewService(
		analysis.NewEngine(fakeAI{}, fakeVectorStore{}),
		app.NewMemoryStore(),
		&slack.Notifier{},
		filepath.Join(tempDir, "reports"),
	)
	buffer := observability.NewBuffer()
	processor := observability.NewProcessor(service, buffer, config.ObservabilityConfig{
		ProcessInterval: 5 * time.Minute,
		BatchMinRecords: 1,
		SourceName:      "opentelemetry",
	}, nil)
	server := NewServer(service, buffer, processor, config.ObservabilityConfig{
		ProcessInterval: 5 * time.Minute,
		BatchMinRecords: 1,
		SourceName:      "opentelemetry",
	})

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if err := writer.WriteField("kind", "log"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fileWriter, err := writer.CreateFormFile("file", "sample.log")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := fileWriter.Write([]byte("panic: nil pointer")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyze", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()

	server.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", recorder.Code)
	}

	entries, err := os.ReadDir(filepath.Join(tempDir, "reports"))
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 report file, got %d", len(entries))
	}
}

func TestHandleOTLPLogsBuffersEntries(t *testing.T) {
	tempDir := t.TempDir()
	service := app.NewService(
		analysis.NewEngine(fakeAI{}, fakeVectorStore{}),
		app.NewMemoryStore(),
		&slack.Notifier{},
		filepath.Join(tempDir, "reports"),
	)
	buffer := observability.NewBuffer()
	processor := observability.NewProcessor(service, buffer, config.ObservabilityConfig{
		ProcessInterval: 5 * time.Minute,
		BatchMinRecords: 1,
		SourceName:      "opentelemetry",
	}, nil)
	server := NewServer(service, buffer, processor, config.ObservabilityConfig{
		ProcessInterval: 5 * time.Minute,
		BatchMinRecords: 1,
		SourceName:      "opentelemetry",
	})

	payload := `{"resourceLogs":[{"resource":{"attributes":[{"key":"service.name","value":{"stringValue":"catalog"}}]},"scopeLogs":[{"logRecords":[{"timeUnixNano":"1710000000000000000","severityText":"ERROR","body":{"stringValue":"panic: nil pointer"}}]}]}]}`
	req := httptest.NewRequest(http.MethodPost, "/otlp/v1/logs", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	server.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", recorder.Code)
	}
	if buffer.PendingCount() != 1 {
		t.Fatalf("expected 1 pending OTEL entry, got %d", buffer.PendingCount())
	}
}
