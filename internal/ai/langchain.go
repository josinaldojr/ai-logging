package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

type LangChainClient struct {
	name     string
	llm      llms.Model
	embedder embeddings.Embedder
}

func NewLangChainClient(cfg config.AIConfig) (*LangChainClient, error) {
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, fmt.Errorf("missing OPENAI_API_KEY")
	}

	options := []openai.Option{
		openai.WithToken(cfg.Token),
		openai.WithModel(cfg.Model),
	}
	if strings.TrimSpace(cfg.BaseURL) != "" {
		options = append(options, openai.WithBaseURL(cfg.BaseURL))
	}

	model, err := openai.New(options...)
	if err != nil {
		return nil, err
	}

	embedder, err := embeddings.NewEmbedder(model)
	if err != nil {
		return nil, err
	}

	return &LangChainClient{
		name:     "langchaingo-openai",
		llm:      model,
		embedder: embedder,
	}, nil
}

func (c *LangChainClient) Name() string {
	return c.name
}

func (c *LangChainClient) GenerateSummary(ctx context.Context, prompt string) (string, error) {
	return llms.GenerateFromSinglePrompt(ctx, c.llm, prompt)
}

func (c *LangChainClient) EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error) {
	return c.embedder.EmbedDocuments(ctx, texts)
}

func (c *LangChainClient) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	return c.embedder.EmbedQuery(ctx, text)
}
