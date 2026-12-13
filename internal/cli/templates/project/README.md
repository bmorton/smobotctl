# Cooking notes

Grill settings, recipes, and a record of cooks, set up by
[`smobotctl init`](https://smobotctl.bmorton.dev/docs/repository/) to be
worked in with an AI agent.

## Using it

Open an agent in this directory, for example `claude`, and talk to it:

- "I have a 12 lb brisket and want to eat at 6 tomorrow. Plan it."
- "How is the pit doing?"
- "Write up today's cook. The bark was great but it was a bit dry."

The agent reads `AGENTS.md` for how to work here. From anywhere in this
directory, `smobotctl` uses the Smobot saved in `smobotctl.yaml`:

```sh
smobotctl status
```

## What is here

| Path | What |
|---|---|
| `smobotctl.yaml` | the Smobot's address and unit. Change it with `smobotctl discover --save` or `smobotctl config` |
| `notes/preferences.md` | your grill and how you like things done. Fill it in; the agent reads it first |
| `recipes/` | your recipes |
| `cooks/` | one directory per cook: readings and notes |
| `AGENTS.md`, `CLAUDE.md` | instructions for the agent. Yours to edit |
| `.claude/skills/` | the guides that ship with smobotctl. Not yours to edit: `smobotctl init` replaces them |
| `.mcp.json` | offers `smobotctl mcp` to agents that use MCP tools |

After you upgrade smobotctl, run `smobotctl init` here again. It refreshes
the guides and leaves every other file alone.

## Keeping it in git

```sh
git init && git add . && git commit -m "Start cooking notes"
```

`smobotctl.yaml` holds an address on your home network, such as
`192.168.1.50`. That is harmless to publish, but leave the file out if you
would rather not.
