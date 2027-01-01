# How Golpher decisions are made

Golpher is maintained in the [go-golpher organization](https://github.com/go-golpher). Start a public issue for a change that affects exported APIs, routing semantics or interoperability. For private reports, follow [SECURITY.md](SECURITY.md).

## Proposing a change

Describe a concrete application, today's behavior and the smallest change that would help. Identify any existing handlers that would behave differently. For performance work, include reproducible [measurements](docs/BENCHMARKS.md).

Discuss the proposal on its issue. Record the chosen behavior in tests and link the discussion from the pull request. Maintainers review changes for compatibility, test coverage and maintenance cost. A roadmap item is a candidate for work, not a release date.

## Participating

Contributors can improve a proposal by reproducing the behavior, checking a migration path or reviewing a translation. See the [contribution guide](CONTRIBUTING.md) and [code of conduct](CODE_OF_CONDUCT.md). For project contacts, see [maintainers](MAINTAINERS.md).
