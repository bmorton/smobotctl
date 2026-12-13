# smobotctl roadmap

The goal: a solid CLI for the Smobot that a person can use at the grill and an
AI agent can drive unattended, working from the local network wherever
possible.

Status: phases 0 and 1 are built. Phase 2 is under way: the read side is
verified on a real device; the rest needs a lit grill.

## Phase 0: project scaffold (done)

Modeled on `bmorton/temporal-operator`, minus everything Kubernetes.

- Go module, [urfave/cli v3](https://cli.urfave.org/), MIT license.
- `Makefile` (`build`, `test`, `lint`, `docs`), golangci-lint pinned as its own
  module under `hack/tools/`.
- CI: lint, test (`-race`), build + stale-docs check + GoReleaser snapshot,
  govulncheck. Plus DCO, PR title, advisory commitlint, zizmor.
- Releases: release-please opens the release PR; merging it runs GoReleaser
  (linux/darwin/windows, amd64/arm64), SBOMs, keyless cosign signature on the
  checksums, SLSA provenance.
- Dependabot with auto-merge for non-major bumps.
- `hack/github-settings.sh`: merge methods, the `main` ruleset, and required
  checks, kept in the repo instead of the GitHub UI.

Not carried over: container images, Helm chart, e2e/nightly, docs site,
change-detection to skip suites (the whole CI run is a couple of minutes).

## Phase 1: local core (done)

- `status`, `watch` (text or NDJSON), `setpoint get|set` (unit suffixes,
  dry-run, refuses while inactive, verifies by reading back), `discover`
  (subnet scan, `--save`), `config` (named devices, default, units), `raw`.
- A client that follows the device's quirks: serialized requests, no
  keep-alive, 30s timeout, one retry on reads, form-encoded setpoint.
- `-o json` everywhere, `null` for unreported readings, documented exit codes,
  JSON errors on stderr.
- Agent docs: `skills/smobotctl/SKILL.md` and `llms.txt`, embedded in the
  binary (`smobotctl skill show`, `smobotctl skill install`).
- Tests against a fake device that behaves like the real one.
- A second skill, `bbq-cooking`: temperatures, timing, and technique for all
  the usual meats, and a Big Green Egg guide. Other grills by contribution.

## Phase 2: prove it on hardware, ship 0.1.0

Done, against an inactive device (2026-12-13): `status` and `raw` work; the
device's web UI and scripts have been read end to end, and they show the local
API is just status, setpoint, and Wi-Fi setup (see
[smobot-api.md](./smobot-api.md)). So there is nothing more to wrap natively,
and phase 3 is the way to add features.

Still to do, during a cook:

1. Run `status` and `watch` mid-cook; save the raw payloads as test fixtures.
   Run `discover` from a machine on the same network.
2. Try `setpoint set` mid-cook: a normal value, a non-multiple of 5, an
   out-of-range value. Confirm the read-back logic and timing.
3. Measure response latency; tune the default watch interval and verify
   timings.
4. See whether `/ajax/getConstants` returns anything while active.
5. Settle the open fields: `time`, `sot`, `flg`, `ld` while inactive, and
   whether the 100-800 range holds on a Celsius unit.
6. Merge the first release PR; check the binaries, signature, and provenance.

## Phase 3: cook automation for agents

What makes this more than a status reader. All local, no cloud.

- `wait` (done): block until a condition holds, with a deadline and its own
  exit code. `--food1 203`, `--grill-within 10` (of setpoint), `--grill-below
  180` (fire dying), `--lid-open`, `--for 5m` (held that long). The agent
  pattern is "tell me when the brisket hits 203".
- `watch --log` and `summary` (done): record readings to an NDJSON file for
  the length of a cook and read it back: min/max, time in range, rate of rise,
  and a rough ETA for a food probe to reach a target. Still open: an ETA that
  understands the stall, and comparing against past cooks.
- Alerts the device does not do locally: food probe targets, pit out of
  range, lid left open, device unreachable. Delivered by `--exec` hook first;
  ntfy/webhook if that proves too bare.
- `simulate` (done): a simulated device with a cook model, so agents and
  people can try commands and build automations without lighting a fire.
- `wifi` (done): the network the device is on and its signal strength, from
  `/ajax/get-networks` (read-only; never the join or rescan calls).

## Phase 4: reach

- Go public (done): the repository is public, with secret scanning, CodeQL,
  private vulnerability reporting, and the website at smobotctl.bmorton.dev
  (all applied by `hack/github-settings.sh`).
- Homebrew (wired up, not yet published): each release writes a cask to the
  shared tap `bmorton/homebrew-tap`, with shell completions generated on
  install. It needs the tap repository and the `HOMEBREW_TAP_TOKEN` secret;
  without them the release skips it. Add `brew install` to the README, the
  site, and `setup.md` once the first cask is there.
- Shell completion and man pages in the release archives.
- `smobotctl mcp` (done): the same operations as MCP tools over stdio, and
  the skills as tools and resources, for agents that cannot run a shell.
  Still open: a way to wait on a condition that fits MCP (a notification or
  task, not a blocked call).
- `smobotctl serve` (done): one poller, shared as Prometheus metrics and a
  cached JSON status, for Grafana and Home Assistant users who would otherwise
  have several pollers fighting over a device that handles one request at a
  time. Still open: MQTT with Home Assistant discovery.

## Phase 5: cloud (only if needed)

The mySMOBOT API is known well enough to build against: token login, device
list, current status, setpoint, alarms, cook graph.

What it would add over local:

- Control and monitoring away from home without a VPN.
- The vendor's food and grill alarms with phone push.
- The vendor's cook graph and archive.

What it costs:

- Storing account credentials or tokens (keychain work on three platforms).
- A dependency on an undocumented service that could change or go away
  without notice.
- A second code path where units, field names, and "online" semantics differ
  from local.

Recommendation: do not build it yet. Phase 3 replaces the alarms and the graph
with local equivalents that work offline, and Tailscale-style access covers
remote use. Revisit if phase 2 shows the local setpoint write is unreliable, or
if away-from-home control without a VPN becomes a real need. If built, it goes
behind `smobotctl cloud login` and a `--via cloud` switch, off by default, with
the local path untouched.
