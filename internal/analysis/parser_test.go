package analysis

import (
	"strings"
	"testing"

	"github.com/josinaldojr/ai-logging/internal/domain"
)

func TestChunkContentSplitsLinesIntoStableBatches(t *testing.T) {
	content := strings.Repeat("line\n", 14)

	chunks := chunkContent("anl-1", domain.KindLog, "sample.log", content, 12)

	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if chunks[0].AnalysisID != "anl-1" {
		t.Fatalf("expected analysis id to be preserved")
	}
	if chunks[1].Index != 1 {
		t.Fatalf("expected second chunk index 1, got %d", chunks[1].Index)
	}
}

func TestDetectFindingsFlagsCriticalSignals(t *testing.T) {
	lines := []string{
		"panic: nil pointer dereference",
		"timeout while waiting for db",
		"TODO remove fallback auth",
	}

	findings := detectFindings(domain.KindLog, lines)

	if len(findings) < 2 {
		t.Fatalf("expected at least 2 findings, got %d", len(findings))
	}
	if findings[0].Severity != domain.SeverityCritical {
		t.Fatalf("expected first finding severity critical, got %s", findings[0].Severity)
	}
}
