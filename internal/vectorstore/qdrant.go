package vectorstore

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/domain"
)

type QdrantStore struct {
	baseURL    string
	collection string
	dimension  int
	client     *http.Client
}

func NewQdrantStore(cfg config.VectorConfig) *QdrantStore {
	return &QdrantStore{
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		collection: cfg.Collection,
		dimension:  cfg.Dimension,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (q *QdrantStore) IndexChunks(ctx context.Context, chunks []domain.Chunk, vectors [][]float32) error {
	if len(chunks) == 0 || len(vectors) == 0 || len(chunks) != len(vectors) {
		return nil
	}

	dimension := q.dimension
	if len(vectors[0]) > 0 {
		dimension = len(vectors[0])
	}
	if err := q.ensureCollection(ctx, dimension); err != nil {
		return err
	}

	type point struct {
		ID      string                 `json:"id"`
		Vector  []float32              `json:"vector"`
		Payload map[string]interface{} `json:"payload"`
	}

	points := make([]point, 0, len(chunks))
	for index, chunk := range chunks {
		points = append(points, point{
			ID:     chunk.ID,
			Vector: vectors[index],
			Payload: map[string]interface{}{
				"analysis_id": chunk.AnalysisID,
				"chunk_index": chunk.Index,
				"kind":        chunk.Kind,
				"source":      chunk.Source,
				"text":        chunk.Text,
			},
		})
	}

	payload := map[string]interface{}{"points": points}
	return q.doJSON(ctx, http.MethodPut, q.baseURL+"/collections/"+q.collection+"/points?wait=true", payload, nil)
}

func (q *QdrantStore) Search(ctx context.Context, vector []float32, limit int) ([]domain.Chunk, error) {
	if len(vector) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 3
	}

	var response struct {
		Result []struct {
			Payload struct {
				AnalysisID string              `json:"analysis_id"`
				ChunkIndex int                 `json:"chunk_index"`
				Kind       domain.AnalysisKind `json:"kind"`
				Source     string              `json:"source"`
				Text       string              `json:"text"`
			} `json:"payload"`
		} `json:"result"`
	}

	payload := map[string]interface{}{
		"vector":       vector,
		"limit":        limit,
		"with_payload": true,
	}
	if err := q.doJSON(ctx, http.MethodPost, q.baseURL+"/collections/"+q.collection+"/points/search", payload, &response); err != nil {
		return nil, err
	}

	chunks := make([]domain.Chunk, 0, len(response.Result))
	for _, item := range response.Result {
		chunks = append(chunks, domain.Chunk{
			Index:      item.Payload.ChunkIndex,
			Kind:       item.Payload.Kind,
			Source:     item.Payload.Source,
			Text:       item.Payload.Text,
			AnalysisID: item.Payload.AnalysisID,
		})
	}

	return chunks, nil
}

func (q *QdrantStore) ensureCollection(ctx context.Context, dimension int) error {
	payload := map[string]interface{}{
		"vectors": map[string]interface{}{
			"size":     dimension,
			"distance": "Cosine",
		},
	}

	return q.doJSON(ctx, http.MethodPut, q.baseURL+"/collections/"+q.collection, payload, nil)
}

func (q *QdrantStore) doJSON(ctx context.Context, method string, url string, body interface{}, out interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("qdrant request failed: %s", strings.TrimSpace(string(raw)))
	}

	if out == nil {
		return nil
	}

	return json.NewDecoder(resp.Body).Decode(out)
}
