package analysis

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/josinaldojr/ai-logging/internal/domain"
)

var whitespacePattern = regexp.MustCompile(`\r\n?`)

func normalizeContent(content string) string {
	normalized := whitespacePattern.ReplaceAllString(content, "\n")
	return strings.TrimSpace(normalized)
}

func splitLines(content string) []string {
	normalized := normalizeContent(content)
	if normalized == "" {
		return nil
	}

	return strings.Split(normalized, "\n")
}

func chunkContent(analysisID string, kind domain.AnalysisKind, source string, content string, chunkSize int) []domain.Chunk {
	lines := splitLines(content)
	if len(lines) == 0 {
		return nil
	}

	if chunkSize <= 0 {
		chunkSize = 12
	}

	chunks := make([]domain.Chunk, 0, (len(lines)/chunkSize)+1)
	for start := 0; start < len(lines); start += chunkSize {
		end := start + chunkSize
		if end > len(lines) {
			end = len(lines)
		}
		index := len(chunks)
		chunks = append(chunks, domain.Chunk{
			ID:         fmt.Sprintf("%s-%03d", analysisID, index),
			Index:      index,
			Kind:       kind,
			Text:       strings.Join(lines[start:end], "\n"),
			Source:     source,
			AnalysisID: analysisID,
		})
	}

	return chunks
}
