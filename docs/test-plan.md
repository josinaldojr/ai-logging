# Test Plan

## Automated Commands
- `go test ./...`
- `go vet ./...`
- `golangci-lint run ./...`

## Manual Test Script
1. Start the application with `go run ./cmd/web`.
2. Open `http://localhost:8080`.
3. Submit a log file containing `panic`, `timeout`, or `503` markers and confirm a report is generated.
4. Submit a pasted code snippet containing `TODO` and confirm the analysis kind can be switched to `code`.
5. Confirm the report shows severity, findings, recommendations, and relevant chunks.
6. Post an OTLP JSON log payload to `/otlp/v1/logs` and confirm the pending observability count increases.
7. Trigger `POST /api/v1/observability/process` or wait for the configured interval and confirm a new scheduled analysis appears.
8. Configure `SLACK_WEBHOOK_URL`, rerun the app, and use the Slack button to confirm delivery.
9. Stop Qdrant or point `QDRANT_URL` to an invalid address and confirm the app still returns a fallback analysis instead of crashing.
10. Remove `OPENAI_API_KEY` and confirm the app still generates a deterministic local summary.

## Coverage Expectations
- Parsing and finding detection must have unit tests.
- HTTP handlers must have request and response coverage.
- Slack and Qdrant adapters must have integration-style tests with `httptest`.
- OpenTelemetry parsing and scheduled processing must have dedicated tests.
- New bugfixes must reproduce the failure in a test before the fix is merged.
