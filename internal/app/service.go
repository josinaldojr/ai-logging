package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/josinaldojr/ai-logging/internal/analysis"
	"github.com/josinaldojr/ai-logging/internal/domain"
	"github.com/josinaldojr/ai-logging/internal/integrations/slack"
)

type Service struct {
	analyzer   *analysis.Engine
	store      Store
	notifier   *slack.Notifier
	reportsDir string
}

func NewService(analyzer *analysis.Engine, store Store, notifier *slack.Notifier, reportsDir string) *Service {
	return &Service{
		analyzer:   analyzer,
		store:      store,
		notifier:   notifier,
		reportsDir: reportsDir,
	}
}

func (s *Service) Analyze(ctx context.Context, req domain.AnalyzeRequest) (domain.Analysis, error) {
	analysisResult, err := s.analyzer.Analyze(ctx, req)
	if err != nil {
		return domain.Analysis{}, err
	}

	if err := os.MkdirAll(s.reportsDir, 0o755); err != nil {
		return domain.Analysis{}, err
	}

	reportPath := filepath.Join(s.reportsDir, analysisResult.ID+".md")
	if err := os.WriteFile(reportPath, []byte(analysisResult.ReportMarkdown), 0o644); err != nil {
		return domain.Analysis{}, err
	}

	if err := s.store.Save(analysisResult); err != nil {
		return domain.Analysis{}, err
	}

	return analysisResult, nil
}

func (s *Service) GetAnalysis(id string) (domain.Analysis, error) {
	return s.store.Get(id)
}

func (s *Service) ListRecent(limit int) []domain.Analysis {
	return s.store.List(limit)
}

func (s *Service) NotifySlack(ctx context.Context, id string) error {
	analysisResult, err := s.store.Get(id)
	if err != nil {
		return err
	}
	if s.notifier == nil {
		return fmt.Errorf("slack notifier is not configured")
	}

	return s.notifier.Notify(ctx, analysisResult)
}
