package analysis

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/josinaldojr/ai-logging/internal/domain"
)

type AIClient interface {
	Name() string
	GenerateSummary(ctx context.Context, prompt string) (string, error)
	EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error)
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
}

type VectorStore interface {
	IndexChunks(ctx context.Context, chunks []domain.Chunk, vectors [][]float32) error
	Search(ctx context.Context, vector []float32, limit int) ([]domain.Chunk, error)
}

type Engine struct {
	ai     AIClient
	vector VectorStore
}

func NewEngine(ai AIClient, vector VectorStore) *Engine {
	return &Engine{ai: ai, vector: vector}
}

func (e *Engine) Analyze(ctx context.Context, req domain.AnalyzeRequest) (domain.Analysis, error) {
	content := normalizeContent(req.Content)
	if content == "" {
		return domain.Analysis{}, fmt.Errorf("content is required")
	}

	kind := req.Kind
	if kind == "" {
		kind = domain.KindLog
	}

	analysisID := generateID()
	findings := detectFindings(kind, splitLines(content))
	severity := highestSeverity(findings)
	recommendations := buildRecommendations(kind, findings)
	chunks := chunkContent(analysisID, kind, req.SourceName, content, 12)
	relevant := bestEffortRelevantChunks(ctx, e.ai, e.vector, chunks, findings)

	summary := buildHeuristicSummary(kind, severity, findings)
	if llmSummary, err := e.ai.GenerateSummary(ctx, buildPrompt(kind, severity, findings, relevant)); err == nil && strings.TrimSpace(llmSummary) != "" {
		summary = strings.TrimSpace(llmSummary)
	}

	analysis := domain.Analysis{
		ID:              analysisID,
		Title:           buildTitle(req.Title, kind, severity),
		Kind:            kind,
		SourceName:      buildSourceName(req.SourceName, kind),
		Status:          domain.StatusCompleted,
		Severity:        severity,
		Summary:         summary,
		Model:           e.ai.Name(),
		Findings:        findings,
		Recommendations: recommendations,
		RelevantChunks:  relevant,
		CreatedAt:       time.Now().UTC(),
	}
	analysis.ReportMarkdown = buildMarkdownReport(analysis)

	return analysis, nil
}

func bestEffortRelevantChunks(ctx context.Context, ai AIClient, vector VectorStore, chunks []domain.Chunk, findings []domain.Finding) []domain.Chunk {
	if len(chunks) == 0 {
		return nil
	}

	texts := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		texts = append(texts, chunk.Text)
	}

	vectors, err := ai.EmbedDocuments(ctx, texts)
	if err == nil && len(vectors) == len(chunks) {
		_ = vector.IndexChunks(ctx, chunks, vectors)
		queryVector, embedErr := ai.EmbedQuery(ctx, buildQuery(findings))
		if embedErr == nil {
			matches, searchErr := vector.Search(ctx, queryVector, 3)
			if searchErr == nil && len(matches) > 0 {
				return matches
			}
		}
	}

	if len(chunks) > 3 {
		return chunks[:3]
	}

	return chunks
}

func detectFindings(kind domain.AnalysisKind, lines []string) []domain.Finding {
	if len(lines) == 0 {
		return nil
	}

	rules := []struct {
		title       string
		severity    domain.Severity
		needle      string
		description string
	}{
		{"Crash detected", domain.SeverityCritical, "panic", "Runtime panic indicates the workload terminated unexpectedly."},
		{"Unhandled exception", domain.SeverityCritical, "exception", "Unhandled exception indicates missing error isolation or recovery."},
		{"Availability degradation", domain.SeverityCritical, "503", "Service unavailable responses suggest upstream or platform instability."},
		{"Latency regression", domain.SeverityWarning, "timeout", "Timeouts suggest degraded dependency response time or saturation."},
		{"Resource pressure", domain.SeverityWarning, "oom", "Out of memory signals suggest memory pressure or unbounded processing."},
		{"Error spike", domain.SeverityWarning, "error", "Error entries indicate failed execution paths that need triage."},
		{"Code risk marker", domain.SeverityWarning, "todo", "Deferred implementation markers can hide unfinished or risky logic."},
	}

	var findings []domain.Finding
	for _, rule := range rules {
		evidence := matchEvidence(lines, rule.needle, 3)
		if len(evidence) == 0 {
			continue
		}

		description := rule.description
		if kind == domain.KindCode && rule.needle == "todo" {
			description = "Code includes TODO markers and should be reviewed before production use."
		}

		findings = append(findings, domain.Finding{
			Title:       rule.title,
			Description: description,
			Severity:    rule.severity,
			Evidence:    evidence,
		})
	}

	sort.Slice(findings, func(i int, j int) bool {
		return severityWeight(findings[i].Severity) > severityWeight(findings[j].Severity)
	})

	return findings
}

func matchEvidence(lines []string, needle string, limit int) []string {
	matches := make([]string, 0, limit)
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), needle) {
			matches = append(matches, line)
			if len(matches) == limit {
				break
			}
		}
	}

	return matches
}

func highestSeverity(findings []domain.Finding) domain.Severity {
	severity := domain.SeverityInfo
	for _, finding := range findings {
		if severityWeight(finding.Severity) > severityWeight(severity) {
			severity = finding.Severity
		}
	}

	return severity
}

func severityWeight(severity domain.Severity) int {
	switch severity {
	case domain.SeverityCritical:
		return 3
	case domain.SeverityWarning:
		return 2
	default:
		return 1
	}
}

func buildRecommendations(kind domain.AnalysisKind, findings []domain.Finding) []string {
	recommendations := []string{
		"Confirm the failure window and impacted user flows before remediation.",
		"Attach the generated report to the incident or change record for traceability.",
	}

	for _, finding := range findings {
		switch finding.Title {
		case "Crash detected":
			recommendations = append(recommendations, "Review the panic stack path and add defensive error handling around the failing component.")
		case "Availability degradation":
			recommendations = append(recommendations, "Inspect upstream dependency health and saturation metrics around 503 responses.")
		case "Latency regression":
			recommendations = append(recommendations, "Compare dependency latency and queue depth before and during the timeout spike.")
		case "Resource pressure":
			recommendations = append(recommendations, "Check memory growth, request concurrency, and chunk sizing to prevent OOM recurrence.")
		case "Code risk marker":
			recommendations = append(recommendations, "Resolve TODO markers or convert them into tracked requirements before release.")
		}
	}

	if len(findings) == 0 && kind == domain.KindCode {
		recommendations = append(recommendations, "Add static analysis and unit tests to validate the reviewed code path.")
	}

	return dedupe(recommendations)
}

func buildHeuristicSummary(kind domain.AnalysisKind, severity domain.Severity, findings []domain.Finding) string {
	if len(findings) == 0 {
		return fmt.Sprintf("The %s input did not expose explicit critical markers. Proceed with manual review and corroborate with observability data.", kind)
	}

	top := findings[0]
	return fmt.Sprintf(
		"The %s analysis identified %d actionable finding(s). Highest severity is %s, led by %s. Immediate triage should focus on the evidence captured in the report and validating the impacted dependency or code path.",
		kind,
		len(findings),
		severity,
		strings.ToLower(top.Title),
	)
}

func buildPrompt(kind domain.AnalysisKind, severity domain.Severity, findings []domain.Finding, chunks []domain.Chunk) string {
	var builder strings.Builder
	builder.WriteString("Act as a senior site reliability engineer. ")
	builder.WriteString(fmt.Sprintf("Analyze this %s incident with severity %s.\n\n", kind, severity))
	builder.WriteString("Findings:\n")
	for _, finding := range findings {
		builder.WriteString(fmt.Sprintf("- %s: %s\n", finding.Title, finding.Description))
	}
	builder.WriteString("\nRelevant chunks:\n")
	for _, chunk := range chunks {
		builder.WriteString(chunk.Text + "\n---\n")
	}
	builder.WriteString("\nProduce a concise incident summary with probable root cause and next actions.")

	return builder.String()
}

func buildQuery(findings []domain.Finding) string {
	if len(findings) == 0 {
		return "root cause and key evidence"
	}

	parts := make([]string, 0, len(findings))
	for _, finding := range findings {
		parts = append(parts, finding.Title)
	}

	return strings.Join(parts, ", ")
}

func buildTitle(title string, kind domain.AnalysisKind, severity domain.Severity) string {
	if trimmed := strings.TrimSpace(title); trimmed != "" {
		return trimmed
	}

	label := string(kind)
	if len(label) > 0 {
		label = strings.ToUpper(label[:1]) + label[1:]
	}

	return fmt.Sprintf("%s analysis - %s", label, severity)
}

func buildSourceName(source string, kind domain.AnalysisKind) string {
	if trimmed := strings.TrimSpace(source); trimmed != "" {
		return trimmed
	}

	return string(kind) + "-input.txt"
}

func dedupe(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}

	return result
}

func generateID() string {
	return fmt.Sprintf("anl-%d", time.Now().UTC().UnixNano())
}
