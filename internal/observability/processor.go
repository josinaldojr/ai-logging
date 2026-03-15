package observability

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
)

type AnalyzerService interface {
	Analyze(ctx context.Context, req domain.AnalyzeRequest) (domain.Analysis, error)
}

type Processor struct {
	service AnalyzerService
	buffer  *Buffer
	config  config.ObservabilityConfig
	logger  *log.Logger
}

func NewProcessor(service AnalyzerService, buffer *Buffer, cfg config.ObservabilityConfig, logger *log.Logger) *Processor {
	if logger == nil {
		logger = log.Default()
	}

	return &Processor{
		service: service,
		buffer:  buffer,
		config:  cfg,
		logger:  logger,
	}
}

func (p *Processor) Start(ctx context.Context) {
	ticker := time.NewTicker(p.config.ProcessInterval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if _, _, err := p.ProcessPending(ctx); err != nil {
					p.logger.Printf("scheduled OTEL processing failed: %v", err)
				}
			}
		}
	}()
}

func (p *Processor) ProcessPending(ctx context.Context) (domain.Analysis, int, error) {
	pending := p.buffer.Drain()
	if len(pending) == 0 {
		return domain.Analysis{}, 0, nil
	}
	if len(pending) < p.config.BatchMinRecords {
		p.buffer.Requeue(pending)
		return domain.Analysis{}, 0, nil
	}

	analysis, err := p.service.Analyze(ctx, domain.AnalyzeRequest{
		Title:      fmt.Sprintf("OpenTelemetry batch analysis - %s", time.Now().UTC().Format(time.RFC3339)),
		Kind:       domain.KindLog,
		Content:    p.renderBatch(pending),
		SourceName: p.config.SourceName,
	})
	if err != nil {
		p.buffer.Requeue(pending)
		return domain.Analysis{}, len(pending), err
	}

	return analysis, len(pending), nil
}

func (p *Processor) PendingCount() int {
	return p.buffer.PendingCount()
}

func (p *Processor) renderBatch(entries []Entry) string {
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		lines = append(lines, formatEntry(entry))
	}
	return strings.Join(lines, "\n")
}

func formatEntry(entry Entry) string {
	parts := []string{
		entry.Timestamp.Format(time.RFC3339),
		"service=" + defaultValue(entry.ServiceName, "unknown"),
		"severity=" + defaultValue(entry.Severity, "UNSPECIFIED"),
		"body=" + entry.Body,
	}
	if entry.TraceID != "" {
		parts = append(parts, "trace_id="+entry.TraceID)
	}
	if entry.SpanID != "" {
		parts = append(parts, "span_id="+entry.SpanID)
	}
	if len(entry.Attributes) > 0 {
		parts = append(parts, "attrs="+formatAttributes(entry.Attributes))
	}
	return strings.Join(parts, " ")
}

func formatAttributes(attributes map[string]string) string {
	pairs := make([]string, 0, len(attributes))
	for key, value := range attributes {
		pairs = append(pairs, key+"="+value)
	}
	sort.Strings(pairs)
	return strings.Join(pairs, ",")
}

func defaultValue(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
