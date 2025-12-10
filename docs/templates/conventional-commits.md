# Conventional Commits (quick ref)

Format:
```
<type>[optional scope]: <description>

[optional body]
[optional footer]
```

Common types: feat, fix, docs, chore, refactor, test, perf, ci, build.

Examples:
- `feat(api): add POST /projects client`
- `docs: add demo workflow guide`
- `chore: add sample PDF + OpenAPI`

Notes:
- Use `BREAKING CHANGE: ...` in the body/footer or `type!:` when behavior changes.
- Keep descriptions short and imperative.
