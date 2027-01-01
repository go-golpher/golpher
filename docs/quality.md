# Quality

Golpher keeps quality gates close to the codebase so contributors can run the same checks locally and in CI.

## Local commands

```bash
gofmt -w *.go
go test ./...
go test -race ./...
go vet ./...
sh scripts/lint.sh
```

## Linting

Golpher uses `golangci-lint` with configuration in `.golangci.yml`.

Install it from the official docs:

```text
https://golangci-lint.run/welcome/install/
```

Then run:

```bash
golangci-lint run ./...
```

## Conventional Commits

Install the local hook:

```bash
sh scripts/install-hooks.sh
```

Accepted format:

```text
<type>(optional-scope): <short summary>
```

Examples:

```text
feat(router): add path params
fix(middleware): preserve http error responses
docs(readme): add star history
```

## CI checks

GitHub Actions currently run:

- CI: format, vet, lint and tests across Go/OS matrix.
- Lint: dedicated `golangci-lint` workflow.
- Coverage: race test with coverage profile.
- Govulncheck: Go vulnerability scanning.
- Snyk: dependency vulnerability scanning through the Snyk GitHub integration.
- CodeQL: GitHub code scanning.

Dependabot keeps Go module metadata and GitHub Actions dependencies up to date.

Commit linting is local-only through `.githooks/commit-msg`; there is no GitHub Actions workflow for commit lint.

## Documentation standards

Documentation should be:

- task-oriented;
- example-driven;
- explicit about contracts and edge cases;
- aligned with `net/http` terminology;
- clear about what belongs in the core package and what should remain an adapter.

## Project workflows

See [repository automation](automation.md) for triggers, reports, release drafts and community forms.
