# Engineering Process

## Documentation Rules
- Store all architecture, process, requirements, and test materials in `docs/`.
- Update `docs/requirements.md` when a new feature is introduced or changed.
- Update `docs/architecture.md` when module boundaries, integrations, or data flow change.
- Update `docs/test-plan.md` whenever manual verification steps change.

## Development Standards
- Use Go as the implementation language and keep packages focused by responsibility.
- Keep APIs versioned under `/api/v1/`.
- Run `gofmt`, `go vet`, `golangci-lint`, and `go test ./...` before merge.
- Prefer interfaces at integration boundaries: AI provider, vector store, chat notifier, and future observability adapters.
- Keep OpenTelemetry integration changes backward compatible with the existing batch processor and OTLP JSON shape expected by the receiver.

## Commit and Branch Conventions
- Features use `feat:` and should map back to a requirement ID.
- Bug corrections use `fix:` and must include a regression test.
- Documentation-only changes use `docs:`.
- Chores such as tooling or CI updates use `chore:`.

## Boilerplate and Review
- Preserve naming patterns, package boundaries, and lint rules established in the bootstrap.
- Every code change must include automated tests and a manual test note when user-facing behavior changes.
- Pull requests should summarize scope, impacted requirements, verification commands, and known limitations.
- Any change to scheduled processing must document the interval, retry behavior, and failure handling in `docs/architecture.md` or a dedicated ADR.
