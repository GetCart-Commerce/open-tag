# Contributing

Read [the local development guide](docs/development/local.md) and [architecture overview](docs/architecture/overview.md) before starting. Check `AGENTS.md` for repository instructions. Discuss interface changes with maintainers before implementing work across service boundaries.

Use a short-lived branch such as `feat/tag-registration` or `fix/health-timeout`. Make focused changes and use Conventional Commit messages such as `feat(api): add tag endpoint`. Preserve your own Git identity. Check it using `git var GIT_AUTHOR_IDENT` and `git var GIT_COMMITTER_IDENT` before committing.

Run `make check` and the relevant integration or browser tests. Update contracts when interfaces change, include a migration for database changes, and document new configuration. Note any check you cannot run in the pull request. Keep credentials, local environment files and build artifacts out of commits.

Open a pull request with the problem, implementation, tests and any operational impact. Maintainers review changes through pull requests. Squash merging is the recommended default. Repository administrators should require passing checks and an approving review for the default branch.

For significant architectural changes, add an architecture decision record with context, the decision, alternatives and consequences. Use the next available number in `docs/decisions`.

All participation in this project is governed by the [Code of Conduct](CODE_OF_CONDUCT.md). By submitting a contribution, you agree that your work will be licensed under the [Apache License, Version 2.0](LICENSE).
