package vectorstore

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
)

func TestQdrantStoreIndexesAndSearches(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/collections/test", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("expected PUT collection, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/collections/test/points", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("expected PUT points, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/collections/test/points/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST search, got %s", r.Method)
		}
		_, _ = w.Write([]byte(`{"result":[{"payload":{"analysis_id":"anl-1","chunk_index":0,"kind":"log","source":"sample.log","text":"panic"}}]}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	store := NewQdrantStore(config.VectorConfig{
		BaseURL:    server.URL,
		Collection: "test",
		Dimension:  3,
	})

	chunks := []domain.Chunk{{
		ID:         "chunk-1",
		Index:      0,
		Kind:       domain.KindLog,
		Source:     "sample.log",
		Text:       "panic",
		AnalysisID: "anl-1",
	}}
	if err := store.IndexChunks(context.Background(), chunks, [][]float32{{1, 0, 0}}); err != nil {
		t.Fatalf("unexpected index error: %v", err)
	}

	results, err := store.Search(context.Background(), []float32{1, 0, 0}, 1)
	if err != nil {
		t.Fatalf("unexpected search error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
}
