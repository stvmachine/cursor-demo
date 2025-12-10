# ADR-0001: Demo Workspace Layout

- Status: Accepted
- Date: 2025-12-09
- Owner: Demo Team
- Context: Need a compact space to showcase how Cursor/Cline use rules and ingest external assets (PDF + OpenAPI) without touching production repos.
- Decision: Create a standalone `cursor-cline-demo` repo with `.cursor/rules`, sample assets in `docs/examples/`, and reusable templates for ADRs and commits.
- Consequences: Keeps demos reproducible and low-risk; requires copying any new sample assets into `docs/examples/` before the session.
- References: `docs/examples/demo-brief.pdf`, `docs/examples/sample-openapi.yaml`, `.cursor/rules/README.md`.
