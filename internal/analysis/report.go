package analysis

import (
	"fmt"
	"strings"
	"time"

	"github.com/josinaldojr/ai-logging/internal/domain"
)

func buildMarkdownReport(analysis domain.Analysis) string {
	var builder strings.Builder

	builder.WriteString("# Incident Analysis Report\n\n")
	builder.WriteString(fmt.Sprintf("- ID: `%s`\n", analysis.ID))
	builder.WriteString(fmt.Sprintf("- Title: %s\n", analysis.Title))
	builder.WriteString(fmt.Sprintf("- Kind: %s\n", analysis.Kind))
	builder.WriteString(fmt.Sprintf("- Severity: %s\n", analysis.Severity))
	builder.WriteString(fmt.Sprintf("- Created At: %s\n\n", analysis.CreatedAt.Format(time.RFC3339)))

	builder.WriteString("## Executive Summary\n\n")
	builder.WriteString(analysis.Summary + "\n\n")

	builder.WriteString("## Findings\n\n")
	if len(analysis.Findings) == 0 {
		builder.WriteString("- No actionable findings were detected.\n\n")
	} else {
		for _, finding := range analysis.Findings {
			builder.WriteString(fmt.Sprintf("### %s\n\n", finding.Title))
			builder.WriteString(fmt.Sprintf("- Severity: %s\n", finding.Severity))
			builder.WriteString(fmt.Sprintf("- Detail: %s\n", finding.Description))
			if len(finding.Evidence) > 0 {
				builder.WriteString("- Evidence:\n")
				for _, entry := range finding.Evidence {
					builder.WriteString(fmt.Sprintf("  - `%s`\n", entry))
				}
			}
			builder.WriteString("\n")
		}
	}

	builder.WriteString("## Recommended Actions\n\n")
	for _, recommendation := range analysis.Recommendations {
		builder.WriteString(fmt.Sprintf("- %s\n", recommendation))
	}
	builder.WriteString("\n")

	builder.WriteString("## Relevant Chunks\n\n")
	for _, chunk := range analysis.RelevantChunks {
		builder.WriteString(fmt.Sprintf("### Chunk %d\n\n", chunk.Index))
		builder.WriteString("```text\n")
		builder.WriteString(chunk.Text + "\n")
		builder.WriteString("```\n\n")
	}

	return builder.String()
}
