# Contributing

Thanks for helping improve Golpher.

## Find a first task

Browse [good first issues](https://github.com/go-golpher/golpher/contribute) or [help wanted](https://github.com/go-golpher/golpher/issues?q=is%3Aopen+is%3Aissue+label%3A%22help+wanted%22). Check the comments and linked pull requests before starting. Leave a short note describing your approach so others can coordinate.

Keep a pull request focused on one behavior. Link the issue, explain what changed and include the actual commands you ran. A failing test that reproduces a bug is a useful first contribution. For a new API, agree on the use case and compatibility constraints in an issue first.

For translations, see [the translation guide](docs/i18n/README.md). For reports involving private data or a vulnerability, follow [SECURITY.md](SECURITY.md).

For design decisions, see [governance](GOVERNANCE.md). The documentation check requires Node.js 18 or newer. It does not require npm packages.

## Development workflow

Golpher is developed with a spec-driven and test-driven workflow:

1. Describe the behavior.
2. Add or update tests.
3. Implement the smallest change that makes tests pass.
4. Refactor while preserving compatibility with `net/http`.

## Local checks

```bash
gofmt -w *.go
node scripts/check-docs.mjs
go test ./...
go vet ./...
sh scripts/lint.sh
```

## Git hooks

Install local hooks after cloning:

```bash
sh scripts/install-hooks.sh
```

The `commit-msg` hook only accepts Conventional Commits:

```text
<type>(optional-scope): <short summary>
```

Allowed types:

- `feat`
- `fix`
- `docs`
- `refactor`
- `test`
- `perf`
- `chore`
- `ci`
- `build`
- `style`
- `revert`

Examples:

```text
feat(router): add wildcard params
fix(middleware): preserve stdlib response wrappers
ci: add golangci-lint
```

Commit linting is intentionally local-only through the `commit-msg` hook.

## Compatibility rule

Golpher should not trade away `net/http` interoperability for framework-specific convenience. If a change breaks common `http.Handler`, `http.ResponseWriter`, middleware, observability, streaming, or request-cancellation behavior, it needs an explicit design discussion first.
