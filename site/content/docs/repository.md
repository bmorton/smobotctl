---
title: A cooking repository
description: "Keep your Smobot settings, recipes, preferences, and a record of every cook in one directory, and work in it with an AI agent."
weight: 4
---

`smobotctl init` sets up a directory that holds everything about your
cooking: the Smobot's settings, your recipes, how you like things done,
and a record of every cook. Open an AI agent there and it has what it
needs to plan a cook, follow it, and write it up.

## Set one up

```console
$ smobotctl --host 192.168.1.50 init ~/cooking
wrote    smobotctl.yaml
wrote    README.md
wrote    AGENTS.md
wrote    CLAUDE.md
wrote    .mcp.json
wrote    notes/preferences.md
wrote    recipes/README.md
wrote    cooks/README.md
guides   .claude/skills/ (2 skills)
```

Leave out `--host` if you have already saved your Smobot with
`discover --save`: `init` copies the devices you have saved. Then fill in
`notes/preferences.md`, and start an agent:

```sh
cd ~/cooking
claude
```

## What is in it

{{< filetree/container >}}
  {{< filetree/folder name="cooking" >}}
    {{< filetree/file name="smobotctl.yaml" >}}
    {{< filetree/file name="AGENTS.md" >}}
    {{< filetree/file name="CLAUDE.md" >}}
    {{< filetree/file name=".mcp.json" >}}
    {{< filetree/folder name="notes" >}}
      {{< filetree/file name="preferences.md" >}}
    {{< /filetree/folder >}}
    {{< filetree/folder name="recipes" >}}
      {{< filetree/file name="brisket.md" >}}
    {{< /filetree/folder >}}
    {{< filetree/folder name="cooks" >}}
      {{< filetree/folder name="2026-07-04-brisket" >}}
        {{< filetree/file name="log.jsonl" >}}
        {{< filetree/file name="notes.md" >}}
      {{< /filetree/folder >}}
    {{< /filetree/folder >}}
    {{< filetree/folder name=".claude/skills" state="closed" >}}
    {{< /filetree/folder >}}
  {{< /filetree/folder >}}
{{< /filetree/container >}}

| Path | What |
|---|---|
| `smobotctl.yaml` | the Smobot's address and unit |
| `AGENTS.md`, `CLAUDE.md` | how the agent should work here. Yours to edit |
| `notes/preferences.md` | your grill, how you like things done, who you cook for. The agent reads it first |
| `recipes/` | your recipes, one file each, in whatever form you like |
| `cooks/` | a directory per cook: the readings, and notes on how it went |
| `.claude/skills/` | the [usage and cooking guides](../agents#skills) |
| `.mcp.json` | offers [`smobotctl mcp`](../agents#mcp) to agents that use MCP tools |

The recipe and the cook above are examples; `init` leaves `recipes/` and
`cooks/` empty apart from a note on what goes in them.

## Settings that travel with the directory

Any smobotctl command run in the directory, or anywhere below it, uses
its `smobotctl.yaml` in place of your own config file. Nothing there
needs `--host`:

```sh
cd ~/cooking/cooks
smobotctl status
smobotctl config path     # says which file is in effect
```

`discover --save` and the `config` commands change that file when you
run them there. `--config`, or `SMOBOTCTL_CONFIG`, still overrides it.

## What the agent is told

`AGENTS.md` asks the agent to:

- look temperatures and times up in the cooking guide, not answer from
  memory
- read your preferences, the recipe, and past cooks of the same cut
  before giving a plan
- ask before changing the setpoint, unless you have told it to manage
  the pit for this cook
- keep each cook's readings in `cooks/<date>-<what>/log.jsonl` and write
  up `notes.md` when the food is off
- write down what it learns, and tell you that it did

It is a starting point. Edit it to suit how you want to work.

## After an upgrade

Run `smobotctl init` in the directory again. It replaces the guides under
`.claude/skills/` with the new version's and leaves every other file as
it is. `--force` replaces the other files too, apart from
`smobotctl.yaml`.

## Keeping it in git

```sh
cd ~/cooking
git init && git add . && git commit -m "Start cooking notes"
```

`smobotctl.yaml` holds an address on your home network, such as
`192.168.1.50`. That is harmless to publish, but leave the file out of a
public repository if you would rather not.
