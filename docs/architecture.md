# Architecture Overview

## Goal
AI Logging is a Go application for incident-oriented analysis of logs and code snippets. The system behaves like a senior site reliability engineer: it triages noisy input, identifies probable failure signals, retrieves semantically relevant chunks, and emits a Markdown report fit for incident tracking or chat delivery. The platform now has two ingestion modes: manual upload through the web UI and continuous intake from an OpenTelemetry-compatible service.

## Components
- `cmd/web`: HTTP entrypoint for the SSR web interface and JSON APIs.
- `internal/web`: Handlers and HTMX-friendly templates.
- `internal/app`: Application service, in-memory analysis store, and report persistence.
- `internal/analysis`: Parsing, chunking, heuristic detection, severity ranking, and report generation.
- `internal/ai`: LangChain Go adapter plus deterministic fallback summarizer and embedder.
- `internal/observability`: OpenTelemetry log ingestion buffer, OTLP payload parsing, and scheduled batch processing.
- `internal/vectorstore`: Qdrant REST adapter for chunk indexing and semantic search.
- `internal/integrations/slack`: Slack webhook notifier for report delivery.

## Request Flow
### Manual Flow
1. A user uploads a log file or pastes code into the web UI.
2. The web layer builds an `AnalyzeRequest` and sends it to the application service.
3. The analysis engine normalizes content, extracts findings, chunks input, and asks the AI client for embeddings.
4. Chunks are indexed in Qdrant and queried back for the most relevant evidence.
5. The engine builds a summary and Markdown report, using LangChain when configured and local heuristics otherwise.
6. The service stores the result in memory and writes the report to `data/reports/`.
7. The UI renders the result immediately, and Slack delivery is optional per analysis.

### Continuous OpenTelemetry Flow
1. An OpenTelemetry Collector or compatible sender posts JSON OTLP log payloads to `/otlp/v1/logs` or `/api/v1/observability/otlp/logs`.
2. The observability layer parses `resourceLogs`, flattens record attributes, and appends the resulting entries to an in-memory pending buffer.
3. A scheduled processor wakes up every 5 minutes by default and consolidates pending log entries into a synthetic analysis request.
4. The existing analysis engine processes that batch like any other log source, producing findings, semantic chunk indexing, and a Markdown report.
5. The generated analysis appears in the same history used by the web UI and APIs.

## Extension Points
- Add Discord by implementing another chat notifier with the same notification contract.
- Add more observability sources by introducing new `LogSource` adapters or collectors without changing analysis logic.
- Replace the in-memory store with a persistent repository when analysis history becomes a product need.
