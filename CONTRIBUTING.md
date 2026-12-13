# Contributing to smobotctl

Thanks for your interest in contributing! This document explains how to get set
up, the conventions we follow, and how to submit changes.

## Code of Conduct

This project adheres to the [Contributor Covenant](./CODE_OF_CONDUCT.md). By
participating, you are expected to uphold this code.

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
make site    # build the website into site/public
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
- The website (`site/`, published at smobotctl.bmorton.dev) is written by
  hand, apart from its command reference, which `make docs` generates too.
  Update the page a change belongs on. `make site-serve` previews it; it
  needs [Hugo extended](https://gohugo.io/installation/), at the version in
  `.github/workflows/site.yml`.
- `skills/smobotctl/SKILL.md` and `llms.txt` teach AI agents to use the CLI and
  are embedded in the binary. Update them by hand when commands, flags, JSON
  output, exit codes, or error codes change.
- `skills/bbq-cooking/` is embedded too. When the meaning of a status field
  changes, check its "Supervising a cook with a Smobot" section.

## Adding a grill guide

The `bbq-cooking` skill (`skills/bbq-cooking/`) teaches AI agents how to plan
and run a cook. Its temperatures and timings apply to every grill; what is
grill-specific (lighting, setups, vent settings, shutdown) lives in one file
per grill under `skills/bbq-cooking/references/grills/`. Today that is only
the Big Green Egg. Guides for kettles, offsets, pellet grills, drums, and other
kamados are very welcome.

1. Copy `skills/bbq-cooking/references/grills/TEMPLATE.md` to
   `<grill>.md` in the same directory (lower case, hyphens:
   `weber-kettle.md`).
2. Fill it in **from your own experience with the grill**. Give numbers a
   person can act on (vent openings, minutes, how much fuel) and say which
   model and size they are for. Temperatures as °F with °C in brackets.
3. Do not repeat cooking temperatures or times; link to the cut references
   instead. If your grill needs a cut cooked differently, say what changes
   and why.
4. Add a row for it to the table at the top of
   `skills/bbq-cooking/references/grills/README.md`, and to the table in
   `skills/bbq-cooking/SKILL.md` if agents should reach for it directly.
5. Run `make test`: it checks that every link inside a skill resolves.
6. Open a PR titled `docs(bbq-cooking): add <grill> guide`.

Corrections to existing guides and cut references follow the same route.
Food-safety figures (the safe minimums in `references/temperatures.md`) must
cite USDA FSIS or an equivalent national authority.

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
