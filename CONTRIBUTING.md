# Contributing to smobotctl

Thanks for your interest in contributing! This document explains how to get set
up, the conventions we follow, and how to submit changes.

## Quickstart

### Prerequisites

- Go (see `go.mod` for the authoritative version).
- `make`.

### Build and test

```sh
make build   # compile to bin/smobotctl
make test    # go test -race
make lint    # golangci-lint
make docs    # regenerate docs/reference.md
```

`make lint` builds the golangci-lint version pinned in
`hack/tools/golangci-lint/go.mod` into `bin/` the first time it runs.

### Testing without a Smobot

Unit tests run against a fake device (`internal/smobottest`) that mimics the
real one's quirks. If you change `internal/smobot`, say in the PR whether you
also tried it on real hardware, and include `smobotctl raw` output if you saw
a payload that the notes in [`docs/smobot-api.md`](./docs/smobot-api.md) do
not cover.

### Documentation that must stay in sync

- `docs/reference.md` is generated: run `make docs` after changing commands or
  flags. CI fails if it is stale.
- `skills/smobotctl/SKILL.md` and `llms.txt` teach AI agents to use the CLI and
  are embedded in the binary. Update them by hand when commands, flags, JSON
  output, exit codes or error codes change.

## Conventional Commits

We **prefer** commit messages that follow the
[Conventional Commits](https://www.conventionalcommits.org/) specification, e.g.:

```
feat(watch): add --until
fix(discover): scan subnets larger than /24
docs: document Celsius devices
```

Common types are `feat`, `fix`, `docs`, `style`, `refactor`, `perf`,
`test`, `build`, `ci`, `chore`, and `revert`.

PRs are squash-merged and **the PR title becomes the commit message on `main`**,
so the PR title must follow the convention; the `PR title` status check
enforces this and is required to merge. Individual commit messages are also
linted, but **that check is non-blocking**. The leading `type:` matters most:
[release-please](https://github.com/googleapis/release-please) uses it to build
the changelog and choose the next version.

### Merge requirements

`main` is protected by a ruleset: changes land only through a squash-merged
pull request with a linear history, and these checks must pass: `Lint`, `Test`,
`Build`, `govulncheck`, `DCO check`, and `PR title`. Dependabot PRs for
non-major updates are auto-merged once those checks pass
(`.github/workflows/dependabot-auto-merge.yml`). The settings themselves are
applied by `hack/github-settings.sh`.

## Developer Certificate of Origin (DCO)

We require all commits to be signed off under the
[Developer Certificate of Origin](https://developercertificate.org/). Add the
`Signed-off-by` trailer to every commit:

```sh
git commit -s -m "feat: add something"
```

CI enforces the DCO on every pull request.

## Pull requests

1. Fork the repository and create a topic branch.
2. Make your change with accompanying tests.
3. Ensure `make test lint docs` all pass and produce no diff.
4. Open a pull request and fill out the template.

## Reporting bugs and requesting features

Use the issue templates under **New Issue**.
