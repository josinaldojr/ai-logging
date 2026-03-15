package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/josinaldojr/ai-logging/internal/ai"
	"github.com/josinaldojr/ai-logging/internal/analysis"
	"github.com/josinaldojr/ai-logging/internal/app"
	"github.com/josinaldojr/ai-logging/internal/config"
	"github.com/josinaldojr/ai-logging/internal/integrations/slack"
	"github.com/josinaldojr/ai-logging/internal/observability"
	"github.com/josinaldojr/ai-logging/internal/vectorstore"
	"github.com/josinaldojr/ai-logging/internal/web"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	aiClient := ai.NewCompositeClient(cfg.AI)
	vectorClient := vectorstore.NewQdrantStore(cfg.Vector)
	analyzer := analysis.NewEngine(aiClient, vectorClient)
	service := app.NewService(analyzer, app.NewMemoryStore(), slack.NewNotifier(cfg.Slack), cfg.ReportsDir)
	otelBuffer := observability.NewBuffer()
	otelProcessor := observability.NewProcessor(service, otelBuffer, cfg.Observability, log.Default())
	otelProcessor.Start(ctx)

	server := &http.Server{
		Addr:              cfg.HTTPAddress(),
		Handler:           web.NewServer(service, otelBuffer, otelProcessor, cfg.Observability),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("ai-logging listening on %s", cfg.HTTPAddress())
	log.Printf("opentelemetry processor running every %s", cfg.Observability.ProcessInterval)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
