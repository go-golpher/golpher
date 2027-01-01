# Working on Golpher

- Read CONTRIBUTING.md, docs/principles.md and the guide for the area you touch. Keep public docs in English except translations under docs/i18n.
- For a behavior change, start with a failing test. Use net/http/httptest for request-level tests. Keep the core free of external dependencies.
- Preserve http.Handler compatibility, request cancellation and response writer behavior. Never retain pooled request or response wrappers after a handler returns.
- Format changed Go files with gofmt. Run go test ./..., go vet ./... and sh scripts/lint.sh. Report checks you could not run.
- For routing or allocation changes, record a baseline and repeat the same benchmarks after the change. See docs/BENCHMARKS.md.
- Run node scripts/check-docs.mjs after documentation changes. Update translations when the quick start changes.
