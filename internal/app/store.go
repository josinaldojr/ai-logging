package app

import (
	"fmt"
	"sort"
	"sync"

	"github.com/josinaldojr/ai-logging/internal/domain"
)

type Store interface {
	Save(analysis domain.Analysis) error
	Get(id string) (domain.Analysis, error)
	List(limit int) []domain.Analysis
}

type MemoryStore struct {
	mu       sync.RWMutex
	analyses map[string]domain.Analysis
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		analyses: make(map[string]domain.Analysis),
	}
}

func (s *MemoryStore) Save(analysis domain.Analysis) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.analyses[analysis.ID] = analysis
	return nil
}

func (s *MemoryStore) Get(id string) (domain.Analysis, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	analysis, ok := s.analyses[id]
	if !ok {
		return domain.Analysis{}, fmt.Errorf("analysis not found")
	}

	return analysis, nil
}

func (s *MemoryStore) List(limit int) []domain.Analysis {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Analysis, 0, len(s.analyses))
	for _, analysis := range s.analyses {
		items = append(items, analysis)
	}
	sort.Slice(items, func(i int, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}

	return items
}
