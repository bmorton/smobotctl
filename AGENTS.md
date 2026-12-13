# Agent & LLM Contributor Guide

This file gives AI coding agents (Claude, Copilot, Codex, etc.) the conventions
for contributing to **smobotctl**. Human contributors should read
[`CONTRIBUTING.md`](./CONTRIBUTING.md) for the full guide.

Looking for how to *use* the CLI as an agent? That is
[`skills/smobotctl/SKILL.md`](./skills/smobotctl/SKILL.md) (also
`smobotctl skill show`), not this file.

> **Status: pre-1.0.** Keep changes focused and avoid introducing breaking
> behavior unless asked.

## Layout

| Path | What |
|---|---|
| `cmd/smobotctl` | `main`: version vars and signal handling only |
| `internal/cli` | the [urfave/cli v3](https://cli.urfave.org/) command tree, output, exit codes |
| `internal/smobot` | client for the device's local HTTP API and status normalization |
| `internal/cooklog` | reads a `watch --log` file and summarizes the cook |
| `internal/config` | the YAML config file (saved devices, units) |
| `internal/smobottest` | a fake device with a fixed payload, for tests |
| `internal/sim` | the simulated device behind `smobotctl simulate`: same API, with a cook model |
| `skills/smobotctl/SKILL.md`, `llms.txt` | agent-facing usage docs for the CLI, embedded in the binary by `assets.go` |
| `skills/bbq-cooking/` | agent skill for the cooking itself: temperatures, timing, grill guides. Embedded too |
| `docs/reference.md` | generated command reference (`make docs`) |
| `docs/smobot-api.md` | what is known about the device and cloud APIs |
| `docs/PLAN.md` | roadmap |

## The CLI contract

Agents and scripts depend on these; changing one is a breaking change and
needs a `BREAKING CHANGE:` footer:

- `-o json` field names and types (`internal/smobot.Status`, the result
  structs in `internal/cli`). Unreported readings are `null`, never omitted.
- Exit codes (the `Exit*` constants in `internal/cli/cli.go`) and error
  `code` strings.
- Results on stdout, diagnostics and errors on stderr.
- MCP tool names, their arguments, and the `code: message` shape of tool
  errors (`internal/cli/mcp.go`). Tool results reuse the CLI's result structs,
  so a JSON field change is an MCP change too.

When you add or change a command, flag, JSON field, exit code or error code,
update `skills/smobotctl/SKILL.md` and `llms.txt` in the same PR and run
`make docs`.

## The device

The Smobot's API is undocumented and the device is fragile. Read
[`docs/smobot-api.md`](./docs/smobot-api.md) before touching
`internal/smobot`. In particular: requests are serialized, connections are not
reused, the timeout is long, and the setpoint write is form-encoded and always
answers "OK". Do not "clean up" any of that. Do not add calls to endpoints
that are not listed there as verified.

## The cooking skill

`skills/bbq-cooking/` is reference material people will cook and eat by.
Do not change a temperature or time from memory: food-safety minimums follow
USDA FSIS, and the rest should come from the contributor's experience or a
source named in the PR. New grills go in
`skills/bbq-cooking/references/grills/` from `TEMPLATE.md`; see "Adding a grill
guide" in `CONTRIBUTING.md`. `make test` checks that links inside each skill
resolve.

Never run tests or experiments against a real device from CI or without the
user asking; tests use `internal/smobottest`.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/). PRs are
squash-merged and **the PR title becomes the commit message on `main`**, so the
PR title must be a Conventional Commit. The `PR title` check enforces this and
is required to merge. Individual commit messages are linted too, but that check
is **non-blocking**. `release-please` derives the changelog and the next
version from the merged commit types.

```
<type>(<optional scope>): <short summary>
```

Common types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`,
`build`, `ci`, `chore`, `revert`.

- `feat:` → minor version bump (e.g. `0.1.0` → `0.2.0` while pre-1.0)
- `fix:` → patch version bump
- A `feat!:` / `fix!:` or a `BREAKING CHANGE:` footer is a **minor** bump while
  pre-1.0 (it will not jump to `1.0.0`).

## Sign-off (DCO)

Every commit must be signed off under the
[Developer Certificate of Origin](https://developercertificate.org/):

```sh
git commit -s -m "feat: add something"
```

The DCO check **is** enforced in CI.

## Build, test, and lint

```sh
make build   # compile to bin/smobotctl
make test    # go test -race
make lint    # golangci-lint (pinned in hack/tools/golangci-lint, built on first use)
make docs    # regenerate docs/reference.md; CI fails if it is stale
```

The project targets the Go version pinned in `go.mod`.

## Releases

Releases are automated by `release-please` and GoReleaser. Do **not** hand-edit
version numbers or `CHANGELOG.md`; let the release PR manage them.
