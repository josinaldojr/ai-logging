package ai

import (
	"context"
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/josinaldojr/ai-logging/internal/config"
)

type Client interface {
	Name() string
	GenerateSummary(ctx context.Context, prompt string) (string, error)
	EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error)
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
}

type FallbackClient struct {
	dimension int
}

func NewFallbackClient(dimension int) *FallbackClient {
	return &FallbackClient{dimension: dimension}
}

func (c *FallbackClient) Name() string {
	return "fallback-hash"
}

func (c *FallbackClient) GenerateSummary(_ context.Context, prompt string) (string, error) {
	lines := strings.Split(strings.TrimSpace(prompt), "\n")
	if len(lines) == 0 {
		return "No prompt context was available.", nil
	}

	return fmt.Sprintf("Fallback summary generated from local heuristics. Context seed: %s", strings.TrimSpace(lines[0])), nil
}

func (c *FallbackClient) EmbedDocuments(_ context.Context, texts []string) ([][]float32, error) {
	vectors := make([][]float32, 0, len(texts))
	for _, text := range texts {
		vectors = append(vectors, c.embed(text))
	}

	return vectors, nil
}

func (c *FallbackClient) EmbedQuery(_ context.Context, text string) ([]float32, error) {
	return c.embed(text), nil
}

func (c *FallbackClient) embed(text string) []float32 {
	vector := make([]float32, c.dimension)
	if c.dimension <= 0 {
		vector = make([]float32, 256)
	}

	words := strings.Fields(strings.ToLower(text))
	for _, word := range words {
		hash := fnv.New32a()
		_, _ = hash.Write([]byte(word))
		index := int(hash.Sum32() % uint32(len(vector)))
		vector[index] += 1
	}

	return vector
}

type CompositeClient struct {
	primary  Client
	fallback Client
}

func NewCompositeClient(cfg config.AIConfig) *CompositeClient {
	fallback := NewFallbackClient(256)
	client, err := NewLangChainClient(cfg)
	if err != nil {
		return &CompositeClient{fallback: fallback}
	}

	return &CompositeClient{
		primary:  client,
		fallback: fallback,
	}
}

func (c *CompositeClient) Name() string {
	if c.primary != nil {
		return c.primary.Name()
	}

	return c.fallback.Name()
}

func (c *CompositeClient) GenerateSummary(ctx context.Context, prompt string) (string, error) {
	if c.primary != nil {
		if summary, err := c.primary.GenerateSummary(ctx, prompt); err == nil && strings.TrimSpace(summary) != "" {
			return summary, nil
		}
	}

	return c.fallback.GenerateSummary(ctx, prompt)
}

func (c *CompositeClient) EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error) {
	if c.primary != nil {
		if vectors, err := c.primary.EmbedDocuments(ctx, texts); err == nil && len(vectors) == len(texts) {
			return vectors, nil
		}
	}

	return c.fallback.EmbedDocuments(ctx, texts)
}

func (c *CompositeClient) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	if c.primary != nil {
		if vector, err := c.primary.EmbedQuery(ctx, text); err == nil && len(vector) > 0 {
			return vector, nil
		}
	}

	return c.fallback.EmbedQuery(ctx, text)
}
