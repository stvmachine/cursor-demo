# Cursor / Cline Demo Space

A lightweight workspace to demo how Cursor/Cline can use local rules plus external assets (PDF + OpenAPI) to guide coding and documentation. Use this repo to showcase prompting patterns, rule loading, ADRs, and conventional commits.

## What's inside
- `.cursor/rules/` — demo rule set (copied from a real project) + README
- `docs/workflow-guide.md` — step-by-step script for the live demo
- `docs/examples/sample-openapi.yaml` — small OpenAPI spec for API-centric prompts
- `docs/templates/adr-template.md` — ADR skeleton
- `docs/templates/conventional-commits.md` — quick commit cheat sheet
- `docs/decisions/` — saved ADRs used in the demo

## Quick start for the demo
1. Open this folder in Cursor and show `.cursor/rules/README.md` to explain rule loading.
2. Ask Cline to summarize `docs/examples/demo-brief.pdf` to prove PDF ingestion.
3. Ask for an endpoint description or client stub using `docs/examples/sample-openapi.yaml`.
4. Record a decision in `docs/decisions/` using the ADR template.
5. Craft a conventional commit message using the cheat sheet.

## Notes
- Keep `.cursor/rules` out of commits (see `014-never-commit-rules.mdc`).
- Use the workflow guide as your live script to stay on track.
- Add any new sample assets under `docs/examples/` so they are easy to load.
