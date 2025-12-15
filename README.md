# Cursor / Cline Demo Space

A lightweight workspace to demo how Cursor/Cline can use local rules plus external assets (PDF + OpenAPI) to guide coding and documentation. Use this repo to showcase prompting patterns, rule loading, ADRs, and conventional commits.

## What's inside
- `.cursor/rules/` — demo rule set (copied from a real project) + README
- `docs/workflow-guide.md` — step-by-step script for the live demo
- `docs/mcp-setup.md` — MCP server configuration guide
- `docs/examples/` — sample assets (PDF, OpenAPI, images, database)
  - `database/` — PostgreSQL example database with setup scripts
- `docs/templates/` — ADR skeleton and commit cheat sheet
- `docs/decisions/` — saved ADRs used in the demo
- `presentation/` — Marp presentation about Cursor & Cline

## Quick start for the demo
1. Open this folder in Cursor and show `.cursor/rules/README.md` to explain rule loading.
2. **Setup MCP servers:**
   - **PDF Reader:** Already installed. Configure in Cursor (see `docs/mcp-setup.md`)
   - **PostgreSQL:** Setup example database:
     ```bash
     cd docs/examples/database
     ./setup.sh
     ```
     Then configure in Cursor MCP settings (see `docs/mcp-setup.md`)
3. Ask Cline to summarize `docs/examples/demo-brief.pdf` to prove PDF ingestion.
4. Ask Cline to explore the database: `"Show me the schema for cursor_demo database"`
5. Ask for an endpoint description or client stub using `docs/examples/sample-openapi.yaml`.
6. Record a decision in `docs/decisions/` using the ADR template.
7. Craft a conventional commit message using the cheat sheet.

## Notes
- Use the workflow guide as your live script to stay on track.
- Add any new sample assets under `docs/examples/` so they are easy to load.
