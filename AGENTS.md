# Repository Guidelines

## Project Structure & Module Organization
This repository is currently docs-first. The only committed project content is `docs/architecture.md`, which describes the AI logging agent concept and intended capabilities.

Keep new work organized by responsibility:
- `docs/` for architecture notes, ADRs, and diagrams.
- `src/` for application code once implementation starts.
- `tests/` for automated coverage that mirrors `src/`.
- `assets/` only if the project needs static images or sample data.

Prefer small, focused modules. For example, use paths such as `src/ingestion/`, `src/analysis/`, and `src/storage/` instead of a single large logging service file.

## Build, Test, and Development Commands
No build, test, or local run scripts are defined yet. If you add executable code, add the corresponding commands to the project manifest (`package.json`, `Makefile`, or equivalent) in the same change.

Useful repo commands today:
- `rg --files` lists all tracked files.
- `Get-Content docs/architecture.md` reads the current architecture note.
- `git status` verifies your working tree before opening a PR.

## Coding Style & Naming Conventions
Use 4 spaces for indentation in prose-like config formats and follow the formatter native to the language you introduce. Keep filenames descriptive and lowercase with separators that match the stack, such as `event-parser.ts`, `log_classifier.py`, or `storage_adapter.go`.

Write concise modules, prefer explicit names over abbreviations, and keep public interfaces stable. Document non-obvious behavior close to the code.

## Testing Guidelines
Add tests with every behavior change. Place tests under `tests/` or next to the source file if the chosen framework expects co-location. Use names that describe behavior, such as `log_classifier_filters_noise`.

Before merging, run the full test suite locally and include any new test command in the repo tooling.

## Commit & Pull Request Guidelines
This repository does not have established commit history yet, so use short imperative commit messages such as `Add ingestion pipeline skeleton`. Keep each commit scoped to one concern.

Pull requests should include:
- a brief summary of the change,
- linked issue or task context,
- test evidence or a note explaining why no tests apply,
- updated docs when architecture or workflow changes.
