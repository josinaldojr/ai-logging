package observability

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Entry struct {
	Timestamp   time.Time
	ObservedAt  time.Time
	Severity    string
	Body        string
	ServiceName string
	TraceID     string
	SpanID      string
	Attributes  map[string]string
}

type Buffer struct {
	mu      sync.Mutex
	entries []Entry
}

func NewBuffer() *Buffer {
	return &Buffer{
		entries: make([]Entry, 0),
	}
}

func (b *Buffer) Add(entries []Entry) int {
	if len(entries) == 0 {
		return 0
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.entries = append(b.entries, entries...)
	return len(entries)
}

func (b *Buffer) PendingCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	return len(b.entries)
}

func (b *Buffer) Drain() []Entry {
	b.mu.Lock()
	defer b.mu.Unlock()

	drained := make([]Entry, len(b.entries))
	copy(drained, b.entries)
	b.entries = b.entries[:0]

	return drained
}

func (b *Buffer) Requeue(entries []Entry) {
	if len(entries) == 0 {
		return
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.entries = append(entries, b.entries...)
}

type otlpLogsRequest struct {
	ResourceLogs []resourceLog `json:"resourceLogs"`
}

type resourceLog struct {
	Resource  resource   `json:"resource"`
	ScopeLogs []scopeLog `json:"scopeLogs"`
}

type resource struct {
	Attributes []attribute `json:"attributes"`
}

type scopeLog struct {
	LogRecords []logRecord `json:"logRecords"`
}

type logRecord struct {
	TimeUnixNano         string      `json:"timeUnixNano"`
	ObservedTimeUnixNano string      `json:"observedTimeUnixNano"`
	SeverityText         string      `json:"severityText"`
	Body                 anyValue    `json:"body"`
	TraceID              string      `json:"traceId"`
	SpanID               string      `json:"spanId"`
	Attributes           []attribute `json:"attributes"`
}

type attribute struct {
	Key   string   `json:"key"`
	Value anyValue `json:"value"`
}

type anyValue struct {
	StringValue string      `json:"stringValue"`
	BoolValue   *bool       `json:"boolValue"`
	IntValue    json.Number `json:"intValue"`
	DoubleValue *float64    `json:"doubleValue"`
}

func ParseOTLPJSON(payload []byte) ([]Entry, error) {
	var request otlpLogsRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return nil, fmt.Errorf("invalid OTLP payload: %w", err)
	}

	entries := make([]Entry, 0)
	for _, resourceLog := range request.ResourceLogs {
		resourceAttributes := flattenAttributes(resourceLog.Resource.Attributes)
		serviceName := resourceAttributes["service.name"]

		for _, scope := range resourceLog.ScopeLogs {
			for _, record := range scope.LogRecords {
				body := strings.TrimSpace(record.Body.String())
				if body == "" {
					body = "[empty log body]"
				}

				entries = append(entries, Entry{
					Timestamp:   parseUnixNano(record.TimeUnixNano),
					ObservedAt:  parseUnixNano(record.ObservedTimeUnixNano),
					Severity:    strings.TrimSpace(record.SeverityText),
					Body:        body,
					ServiceName: serviceName,
					TraceID:     strings.TrimSpace(record.TraceID),
					SpanID:      strings.TrimSpace(record.SpanID),
					Attributes:  flattenAttributes(record.Attributes),
				})
			}
		}
	}

	return entries, nil
}

func flattenAttributes(attributes []attribute) map[string]string {
	if len(attributes) == 0 {
		return nil
	}

	flat := make(map[string]string, len(attributes))
	for _, attribute := range attributes {
		flat[attribute.Key] = attribute.Value.String()
	}

	return flat
}

func parseUnixNano(value string) time.Time {
	if value == "" {
		return time.Now().UTC()
	}

	parsed, err := json.Number(value).Int64()
	if err != nil || parsed <= 0 {
		return time.Now().UTC()
	}

	return time.Unix(0, parsed).UTC()
}

func (v anyValue) String() string {
	switch {
	case v.StringValue != "":
		return v.StringValue
	case v.BoolValue != nil:
		if *v.BoolValue {
			return "true"
		}
		return "false"
	case v.IntValue != "":
		return v.IntValue.String()
	case v.DoubleValue != nil:
		return fmt.Sprintf("%g", *v.DoubleValue)
	default:
		return ""
	}
}
