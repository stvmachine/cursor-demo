# Rule Set for the Cursor/Cline Demo

- `010-workflow.mdc` — start/end-of-task reminders
- `011-conventional-commits.mdc` — only used when crafting commit messages
- `012-minimal-code-changes.mdc` — keep edits small and targeted
- `013-general-coding-principles.mdc` — readability/maintainability focus
- `015-git-branch-protection.mdc` — avoid pushing to `main` directly
- `020-demo-codebase-structure.mdc` — layout for this demo repo
- `030-bug-handling-with-todo-comments.mdc` — log known issues via TODOs
- `031-vitest-unit-testing.mdc` — guidance when adding tests (opt-in)
- `999-mdc-format.mdc` — how to author new rule files
- `persona--senior-full-stack-developer.mdc` — persona baseline

How Cursor/Cline uses these rules:
- Files with `alwaysApply: true` load automatically.
- Others load when you work on matching globs or when the description fits the request.
- You can explicitly reference a rule (e.g., `011-conventional-commits.mdc`) in chat to force-load it.

If you add new rules for this repo, keep them short, scoped.
