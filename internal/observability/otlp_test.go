package observability

import (
	"context"
	"testing"
	"time"

	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
)

func TestParseOTLPJSONExtractsEntries(t *testing.T) {
	payload := []byte(`{
	  "resourceLogs": [{
	    "resource": {
	      "attributes": [
	        {"key":"service.name","value":{"stringValue":"checkout"}}
	      ]
	    },
	    "scopeLogs": [{
	      "logRecords": [{
	        "timeUnixNano":"1710000000000000000",
	        "severityText":"ERROR",
	        "traceId":"abc123",
	        "spanId":"def456",
	        "body":{"stringValue":"panic: payment timeout"},
	        "attributes":[
	          {"key":"http.status_code","value":{"intValue":"503"}}
	        ]
	      }]
	    }]
	  }]
	}`)

	entries, err := ParseOTLPJSON(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].ServiceName != "checkout" {
		t.Fatalf("expected service name checkout, got %s", entries[0].ServiceName)
	}
	if entries[0].Attributes["http.status_code"] != "503" {
		t.Fatalf("expected status code attribute to be preserved")
	}
}

type fakeAnalyzerService struct {
	lastRequest domain.AnalyzeRequest
}

func (f *fakeAnalyzerService) Analyze(_ context.Context, req domain.AnalyzeRequest) (domain.Analysis, error) {
	f.lastRequest = req
	return domain.Analysis{
		ID:         "anl-otel-1",
		Kind:       req.Kind,
		SourceName: req.SourceName,
		Summary:    "scheduled analysis completed",
		CreatedAt:  time.Now().UTC(),
	}, nil
}

func TestProcessorProcessesPendingEntries(t *testing.T) {
	buffer := NewBuffer()
	buffer.Add([]Entry{{
		Timestamp:   time.Unix(1710000000, 0).UTC(),
		Severity:    "ERROR",
		Body:        "panic: dependency failure",
		ServiceName: "payments",
	}})
	service := &fakeAnalyzerService{}
	processor := NewProcessor(service, buffer, config.ObservabilityConfig{
		ProcessInterval: time.Minute,
		BatchMinRecords: 1,
		SourceName:      "opentelemetry",
	}, nil)

	analysis, processed, err := processor.ProcessPending(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if processed != 1 {
		t.Fatalf("expected 1 processed entry, got %d", processed)
	}
	if analysis.ID == "" {
		t.Fatalf("expected analysis to be returned")
	}
	if service.lastRequest.SourceName != "opentelemetry" {
		t.Fatalf("expected source name to be forwarded")
	}
	if buffer.PendingCount() != 0 {
		t.Fatalf("expected buffer to be drained")
	}
}
