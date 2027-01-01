# Repository automation

| Workflow | Trigger | Result |
| --- | --- | --- |
| [Documentation](../.github/workflows/docs.yml) | Pull request, main, manual | Checks local Markdown targets and the six translated quick starts. Run locally with `node scripts/check-docs.mjs`. |
| [Benchmarks](../.github/workflows/benchmark.yml) | Tuesday 05:42 UTC or manual | Five samples per benchmark with allocation metrics, CPU and Go environment. Download the artifact within 30 days. Follow the [comparison guide](BENCHMARKS.md). |
| [Prepare draft release](../.github/workflows/release.yml) | Manual on main | Select an existing version tag without a release. Review the draft generated from [release categories](../.github/release.yml) before publishing. |
| [Inactive work](../.github/workflows/stale.yml) | Monday 07:14 UTC or manual | Lists issues and PRs idle for 60 days in the run summary. It never closes or labels them. |
| [Welcome](../.github/workflows/welcome.yml) | First-time PR opened | Posts a short checklist for a new contributor. |
| [Labels](../.github/workflows/labeler.yml) | PR opened, updated or reopened | Adds documentation, github_actions or dependencies based on filenames. Existing labels remain intact. |

The two PR metadata workflows use the base branch definition. Keep them independent of checkout, builds and code supplied in pull requests.

## Community forms

Issue forms cover bugs, features, documentation, translation, performance and usage questions. Keep the private reporting link in the [issue chooser](../.github/ISSUE_TEMPLATE/config.yml).

Discussion forms are matched by category slug. After enabling Discussions, check that Ideas, Q&A and Show and tell use `ideas`, `q-a` and `show-and-tell`. Rename a form if the repository uses a custom slug.
