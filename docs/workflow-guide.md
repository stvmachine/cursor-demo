# Cursor/Cline Demo Script

A short, repeatable flow to show how Cursor/Cline use rules, PDFs, and Swagger/OpenAPI.

## Pre-demo (2 minutes)
- Open `.cursor/rules/README.md` and point out always-on vs on-demand rules.
- Mention the sample assets in `docs/examples/`.
- Note: keep `.cursor/rules` out of commits.

## Live flow (8–10 minutes)
1) **Load rules + persona**
   - Ask: “Please load the demo rules and act as a senior full-stack dev.”
   - Mention `020-demo-codebase-structure.mdc` for layout.

2) **PDF ingestion**
   - Prompt: “Summarize the key points from `docs/examples/demo-brief.pdf`.”
   - Follow-up: “Draft 3 bullet requirements based on the PDF.”

3) **Swagger/OpenAPI usage**
   - Prompt: “From `docs/examples/sample-openapi.yaml`, list the endpoints and sample payloads.”
   - Follow-up: “Generate a TypeScript fetch wrapper for `/projects` using that spec.”

4) **Decision capture (ADR)**
   - Create a new file in `docs/decisions/` from `docs/templates/adr-template.md`.
   - Prompt: “Fill the ADR template to record the choice to expose `/projects` with POST/GET.”

5) **Conventional commit prep**
   - Prompt: “Give me a conventional commit message summarizing the wrapper addition.”
   - Mention `docs/templates/conventional-commits.md`.

6) **Wrap-up**
   - Highlight minimal changes rule + TODO rule for known gaps.
   - Call out how to add new assets to `docs/examples/`.

## Prompt snippets
- “Load `011-conventional-commits.mdc` and draft a commit for the new client wrapper.”
- “Use `030-bug-handling-with-todo-comments.mdc` to note missing auth in the API spec.”
- “What rules are active right now?”

## Tips
- Keep each ask small; chain requests rather than one mega-prompt.
- If Cline misses a file, explicitly reference the path (absolute or relative).
- Remind that rules can be explicitly loaded by name when needed.
