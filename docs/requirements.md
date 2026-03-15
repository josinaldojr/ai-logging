# Requirements

## Feature Requirements
- FEAT-001: The system must accept local uploads of log files and pasted source snippets through a simple web application.
- FEAT-002: The system must analyze logs and code using a senior SRE lens and produce a structured incident summary.
- FEAT-003: The system must chunk uploaded content, generate embeddings, and index chunks in Qdrant for semantic retrieval.
- FEAT-004: The system must support LangChain Go integration for LLM-based summarization when provider credentials are configured.
- FEAT-005: The system must generate a Markdown report with summary, findings, evidence, severity, and recommended actions.
- FEAT-006: The system must accept OpenTelemetry log ingestion over HTTP and keep newly received log records buffered for processing.
- FEAT-007: The system must process buffered OpenTelemetry logs on a scheduled interval, defaulting to every 5 minutes.
- FEAT-008: The system must support Slack notification in the MVP and keep interfaces ready for Discord and other chat or observability adapters.
- FEAT-009: The system must keep architecture, process, and test artifacts under `docs/`.

## Bugfix Policy
- All defect corrections must be tracked as bugfix work items.
- Commits for defect corrections must use `fix:` and reference the impacted requirement when applicable.
- Regressions must add or update automated tests before merge.

## Non-Functional Requirements
- NFR-001: Code must pass `gofmt`, `go vet`, `golangci-lint`, and `go test ./...`.
- NFR-002: The application must remain usable without live LLM credentials by falling back to deterministic local embeddings and summaries.
- NFR-003: Public APIs must remain under `/api/v1/`.
- NFR-004: Scheduled observability processing must be configurable through environment variables, with a safe default of `5m`.
