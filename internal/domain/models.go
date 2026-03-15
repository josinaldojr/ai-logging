package domain

import "time"

type AnalysisKind string

const (
	KindLog  AnalysisKind = "log"
	KindCode AnalysisKind = "code"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type AnalysisStatus string

const (
	StatusCompleted AnalysisStatus = "completed"
	StatusFailed    AnalysisStatus = "failed"
)

type Analysis struct {
	ID              string         `json:"id"`
	Title           string         `json:"title"`
	Kind            AnalysisKind   `json:"kind"`
	SourceName      string         `json:"source_name"`
	Status          AnalysisStatus `json:"status"`
	Severity        Severity       `json:"severity"`
	Summary         string         `json:"summary"`
	ReportMarkdown  string         `json:"report_markdown"`
	Model           string         `json:"model"`
	Findings        []Finding      `json:"findings"`
	Recommendations []string       `json:"recommendations"`
	RelevantChunks  []Chunk        `json:"relevant_chunks"`
	CreatedAt       time.Time      `json:"created_at"`
}

type Finding struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Severity    Severity `json:"severity"`
	Evidence    []string `json:"evidence"`
}

type Chunk struct {
	ID         string       `json:"id"`
	Index      int          `json:"index"`
	Kind       AnalysisKind `json:"kind"`
	Text       string       `json:"text"`
	Source     string       `json:"source"`
	AnalysisID string       `json:"analysis_id"`
}

type AnalyzeRequest struct {
	Title      string
	Kind       AnalysisKind
	Content    string
	SourceName string
}
