---
title: Agents and scripts
description: "Drive smobotctl from a script or an AI agent: JSON output, exit codes, the skills that ship in the binary, and the MCP server."
weight: 4
---

smobotctl is meant to be as dependable for a program as it is pleasant
for a person. An agent can use it through a shell, or as MCP tools.

## JSON and exit codes

Every command takes `-o json`. Results go to stdout and errors to stderr,
and the exit code says what kind of failure it was.

```sh
smobotctl -o json status | jq .grill_temp
smobotctl -o json watch -i 30s | jq --unbuffered -c '{t: .timestamp, grill: .grill_temp, food: .food1_temp}'
```

A reading the device is not reporting, such as an unplugged probe, is
`null`. It is never left out and never zero.

| Exit | Meaning |
|---|---|
| 0 | ok |
| 1 | another error |
| 2 | bad flags or arguments |
| 3 | the device is unreachable |
| 4 | no device selected, or a config file that cannot be used |
| 5 | the device refused or did not apply a change |
| 6 | a `wait` deadline passed before its condition held |

With `-o json`, an error is an object on stderr:

```json
{"error": {"code": "unreachable", "message": "…", "hint": "…"}}
```

Field names, exit codes, and error codes are a contract: changing one is a
breaking change.

## Skills

Two guides for agents ship inside the binary, so they always match the
version that is installed:

| Skill | What it covers |
|---|---|
| `smobotctl` | driving this tool: the output fields, the setpoint rules, what to do for each error |
| `bbq-cooking` | [the cooking itself](../cooking-guide): temperatures, timing, fire setup |

```sh
smobotctl skill install                  # both, into ~/.claude/skills for Claude Code
smobotctl skill install --dir ./skills   # or somewhere else
smobotctl skill list                     # what is included
smobotctl skill show bbq-cooking         # print one, for any other agent
smobotctl skill show bbq-cooking --file references/pork.md
```

A short index for language models is at [`/llms.txt`](/llms.txt), and
`smobotctl skill show --llms` prints the same.

## MCP

For agents that use MCP tools instead of a shell, the same binary is an
MCP server over stdio.

{{< tabs >}}
{{< tab name="Claude Code" selected=true >}}
```sh
claude mcp add smobot -- smobotctl mcp
claude mcp add smobot -- smobotctl --host 192.168.1.50 mcp   # with an explicit device
```
{{< /tab >}}
{{< tab name="Other clients" >}}
```json
{
  "mcpServers": {
    "smobot": {
      "command": "smobotctl",
      "args": ["--host", "192.168.1.50", "mcp"]
    }
  }
}
```
{{< /tab >}}
{{< /tabs >}}

| Tool | What it does |
|---|---|
| `status` | one reading |
| `set_setpoint` | change the target; `dry_run` to check first |
| `wifi` | the network and its signal strength |
| `discover`, `list_devices` | find and list devices |
| `cook_summary` | summarize a `watch --log` file |
| `list_guides`, `read_guide` | the usage and cooking guides, so that the agent looks a temperature up instead of guessing |

Tool results have the same fields as `-o json`. The guides are also MCP
resources, under `smobotctl://guides/`.

There is no tool that waits. A call that blocks for hours does not suit
MCP, so an agent that is following a cook reads `status` from time to
time.

## Advice for an agent

The `smobotctl` skill says all of this at more length.

- Ask for JSON, and trust `null` to mean "not reported".
- Send one request at a time to a device, and poll no faster than every
  10 seconds. It is slow and handles one request at a time.
- Keep the default 30-second timeout.
- The `units` field is what smobotctl assumed, since the device cannot
  say. If the numbers look wrong for a grill, ask the person.
- Use `set_setpoint` with `dry_run`, or `setpoint set --dry-run`, before
  changing anything, and tell the person what you changed.
