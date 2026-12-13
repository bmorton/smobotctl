# smobotctl

A command-line tool for the [Smobot](https://smobot.com) kamado/BBQ damper
controller. It talks to the device over your local network: no cloud account,
no login, just the device's IP address.

Built to be pleasant at a terminal and dependable when an AI agent is driving.

Documentation: **[smobotctl.bmorton.dev](https://smobotctl.bmorton.dev)**

> **Status: pre-1.0.** Reading works on real hardware; changing the setpoint
> has not been tried on a live cook yet. The Smobot's API is undocumented, so
> smobotctl is built from the device's own web UI and other people's clients
> ([what we know and how sure we are](docs/smobot-api.md)).

```console
$ smobotctl status
Smobot     192.168.1.50 (active)
Grill      219°F
Setpoint   225°F
Food 1     141°F
Food 2     -
Damper     30%
Lid        closed
Cook time  00:00:00

$ smobotctl setpoint set 250
setpoint on 192.168.1.50: 225°F -> 250°F (confirmed)
```

## Install

```sh
curl -fsSL https://smobotctl.bmorton.dev/install.sh | sh    # Linux and macOS, into ~/.local/bin
go install github.com/bmorton/smobotctl/cmd/smobotctl@latest
```

Or have an AI agent do the whole setup. Paste this into Claude Code or
another agent that can run commands:

```text
Set up smobotctl and a cooking repository for me by following the
instructions at https://smobotctl.bmorton.dev/setup.md. Do both parts.
Put the repository in ~/cooking.
```

[What it will do, and prompts for only the tool or only the
repository](https://smobotctl.bmorton.dev/docs/agent-setup/).

Or build from a checkout with `make build` (binary in `bin/`). Release
binaries for Linux, macOS, and Windows are attached to each
[GitHub release](https://github.com/bmorton/smobotctl/releases).

## Find your Smobot

```sh
smobotctl discover --save
```

This scans the networks your machine is on and saves what it finds, so later
commands need no address. If the Smobot is on another network (an IoT VLAN),
name it: `smobotctl discover --subnet 10.0.30.0/24 --save`.

Or skip the config file entirely:

```sh
smobotctl --host 192.168.1.50 status
export SMOBOT_HOST=192.168.1.50
```

The Smobot's own menu shows its IP address once it has joined your Wi-Fi.

## Commands

| | |
|---|---|
| `smobotctl status` | one reading: grill, setpoint, food probes, damper, lid |
| `smobotctl watch [-i 30s] [-n 10]` | a line per reading until interrupted |
| `smobotctl watch --log cook.jsonl` | ...and keep every reading in a file |
| `smobotctl summary cook.jsonl [--food1-target 203]` | how the cook has gone, rate of rise, rough ETA |
| `smobotctl wait --food1 203 [--deadline 14h]` | block until a condition holds, then exit |
| `smobotctl setpoint get` | the current target |
| `smobotctl setpoint set 225` | change the target (`225f` and `107c` also work) |
| `smobotctl discover [--save] [--subnet CIDR]` | find Smobots on the network |
| `smobotctl wifi [--networks]` | the network the device is on and its signal strength |
| `smobotctl config add\|list\|use\|remove\|units` | saved devices |
| `smobotctl init [dir]` | set up a repository for settings, recipes, and cook records, to work in with an agent |
| `smobotctl raw [path]` | the device's untouched response |
| `smobotctl simulate [--speed 60]` | a simulated Smobot to try all of the above against |
| `smobotctl skill list\|show\|install` | the guides for AI agents |
| `smobotctl serve [--listen :9464]` | one poller for everyone: Prometheus `/metrics`, JSON `/status`, `/healthz` |
| `smobotctl mcp` | an MCP server (stdio) with the same operations and the guides |

Global flags: `--host`/`-H`, `--device`/`-d`, `--output`/`-o text|json`,
`--units`/`-u f|c`, `--timeout`, `--config`. Full detail in the
[command reference](docs/reference.md) or `smobotctl <command> --help`.

## Things worth knowing

**Celsius.** The Smobot reports bare numbers in whichever unit you chose on
the controller, and gives no hint which. smobotctl assumes Fahrenheit. If
yours is set to Celsius, say so once:

```sh
smobotctl config units c          # or --units c on any command
```

**It is slow.** The device can take many seconds to answer and handles one
request at a time. smobotctl waits up to 30 seconds and retries reads once.
Avoid running several pollers (smobotctl, Home Assistant, the phone app on
Wi-Fi) against it at high frequency.

**Setpoint changes need an active cook.** The device ignores them otherwise,
and there is no way to start a cook remotely. It also answers "OK" whether or
not it took the value, so smobotctl reads the setpoint back and tells you if
it did not stick. Use multiples of 5.

**No security.** The device's API has no password. Anyone on your network can
do what smobotctl does.

## Scripting and agents

Every command takes `-o json`. Results go to stdout, errors to stderr, and the
exit code says what kind of failure it was:

| exit | meaning |
|---|---|
| 0 | ok |
| 1 | other error |
| 2 | bad flags or arguments |
| 3 | device unreachable |
| 4 | no device selected, or unusable config |
| 5 | the device refused or did not apply a change |
| 6 | a `wait` deadline passed before its condition held |

```sh
smobotctl wait --food1 203 --deadline 14h && say "brisket is ready to probe"
smobotctl -o json status | jq .grill_temp
smobotctl -o json watch -i 30s | jq --unbuffered -c '{t: .timestamp, grill: .grill_temp, food: .food1_temp}'
```

Readings the device is not reporting (an unplugged probe) are `null`.

For AI agents, two skills ship inside the binary:

- [`smobotctl`](skills/smobotctl/SKILL.md): driving this CLI. The output
  schema, the setpoint rules, what to do for each error.
- [`bbq-cooking`](skills/bbq-cooking/SKILL.md): the cooking itself. Pit and
  internal temperatures, timing, wrapping, and resting for beef, pork, poultry,
  lamb, game, and seafood; fire setup and lighting, with a full guide for the
  Big Green Egg and other kamados. It works without a Smobot too.

```sh
smobotctl skill install                  # both, into ~/.claude/skills for Claude Code
smobotctl skill list                     # what is included
smobotctl skill show bbq-cooking         # print one, for any other agent
smobotctl skill show bbq-cooking --file references/pork.md
```

### A repository to cook from

Keep your settings, recipes, preferences, and a record of every cook in one
directory, and work in it with an agent:

```sh
smobotctl --host 192.168.1.50 init ~/cooking
cd ~/cooking && claude
```

`init` writes `smobotctl.yaml` (so nothing there needs `--host`), an
`AGENTS.md` that tells the agent how to plan, log, and write up a cook, both
skills, an `.mcp.json`, and `notes/`, `recipes/`, and `cooks/`. Run it again
after an upgrade to refresh the skills; it leaves your files alone.
[More](https://smobotctl.bmorton.dev/docs/repository/).

### MCP

For agents that use MCP tools rather than a shell, the same binary is an MCP
server over stdio:

```sh
claude mcp add smobot -- smobotctl mcp                      # Claude Code
claude mcp add smobot -- smobotctl --host 192.168.1.50 mcp  # with an explicit device
```

```json
{"mcpServers": {"smobot": {"command": "smobotctl", "args": ["--host", "192.168.1.50", "mcp"]}}}
```

| Tool | |
|---|---|
| `status` | one reading |
| `set_setpoint` | change the target; `dry_run` to check first |
| `wifi` | network and signal strength |
| `discover`, `list_devices` | find and list devices |
| `cook_summary` | summarize a `watch --log` file |
| `list_guides`, `read_guide` | the cooking and usage guides, so the agent looks temperatures up instead of guessing |

The guides are also exposed as MCP resources (`smobotctl://guides/...`). Tool
results have the same fields as `-o json`.

[`llms.txt`](llms.txt) is the short index. Cook on something other than a
kamado? [Grill guides are wanted](CONTRIBUTING.md#adding-a-grill-guide).

## Metrics and sharing one poller

The device answers one request at a time, so several things polling it
directly get in each other's way. `smobotctl serve` polls once and shares the
result:

```sh
smobotctl serve --listen 0.0.0.0:9464 --interval 30s
curl -s localhost:9464/metrics | grep smobot_grill
# smobot_grill_temperature{host="192.168.1.50",unit="f"} 229
```

`/metrics` is Prometheus text format, `/status` is the same JSON as
`smobotctl -o json status`, and `/healthz` is 503 while the device is
unreachable. Readings the device is not reporting are left out of `/metrics`
rather than exported as zero, and no temperatures are exported while it is
unreachable. It is read-only and unauthenticated; it listens on localhost
unless you say otherwise.

## Configuration

`smobotctl config path` prints the file's location
(`~/.config/smobotctl/config.yaml` on Linux). It is plain YAML:

```yaml
default: patio
units: f
devices:
  patio:
    host: 192.168.1.50
  cabin:
    host: 10.0.30.12
    units: c
```

A `smobotctl.yaml` in the directory you are in, or in one above it, is used
in place of that file. That is how a cooking repository carries its own
settings.

| Environment variable | Same as |
|---|---|
| `SMOBOT_HOST` | `--host` |
| `SMOBOT_DEVICE` | `--device` |
| `SMOBOTCTL_OUTPUT` | `--output` |
| `SMOBOTCTL_UNITS` | `--units` |
| `SMOBOTCTL_TIMEOUT` | `--timeout` |
| `SMOBOTCTL_CONFIG` | `--config` |

## What it does not do

The device's local API has no way to start or stop a cook, set food probe
alarms, run ramp programs, tune the PID, or show history, so neither does
smobotctl. It keeps its own log instead (`watch --log`, `summary`). More is
on the [roadmap](docs/PLAN.md), which also covers what the mySMOBOT cloud API would
add and why it is not used so far.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md); AI coding agents, [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE).

smobotctl is an independent project. It is not affiliated with, endorsed by, or
supported by Smobot or Big Green Egg; those names belong to their owners. The
device API it uses is undocumented and may change with a firmware update.

The cooking guidance in the `bbq-cooking` skill is general information, not
professional food-safety advice. Its safe minimum temperatures follow USDA
FSIS; check a thermometer, and your local guidance, rather than a table.
