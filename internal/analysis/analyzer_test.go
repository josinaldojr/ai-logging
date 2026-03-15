package analysis

import (
	"context"
	"strings"
	"testing"

	"github.com/josinaldojr/ai-logging/internal/domain"
)

type fakeAI struct{}

func (fakeAI) Name() string { return "fake" }

func (fakeAI) GenerateSummary(_ context.Context, _ string) (string, error) {
	return "LLM summary", nil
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

type fakeVectorStore struct {
	chunks []domain.Chunk
}

func (f *fakeVectorStore) IndexChunks(_ context.Context, chunks []domain.Chunk, _ [][]float32) error {
	f.chunks = chunks
	return nil
}

func (f *fakeVectorStore) Search(_ context.Context, _ []float32, _ int) ([]domain.Chunk, error) {
	if len(f.chunks) > 2 {
		return f.chunks[:2], nil
	}

	return f.chunks, nil
}

func TestAnalyzeBuildsReportAndRecommendations(t *testing.T) {
	engine := NewEngine(fakeAI{}, &fakeVectorStore{})

	result, err := engine.Analyze(context.Background(), domain.AnalyzeRequest{
		Kind:       domain.KindLog,
		Content:    "panic: worker crashed\ntimeout while waiting for db\nerror processing request",
		SourceName: "incident.log",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Severity != domain.SeverityCritical {
		t.Fatalf("expected severity critical, got %s", result.Severity)
	}
	if !strings.Contains(result.ReportMarkdown, "Incident Analysis Report") {
		t.Fatalf("expected markdown report header")
	}
	if len(result.Recommendations) == 0 {
		t.Fatalf("expected recommendations")
	}
	if result.Summary != "LLM summary" {
		t.Fatalf("expected LLM summary to override heuristic summary")
	}
}
