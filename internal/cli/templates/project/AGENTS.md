# Working in this repository

This is a cooking repository: one household's grill settings, recipes,
preferences, and a record of past cooks. The grill has a Smobot controller,
which you reach with `smobotctl`.

Read this file, then `notes/preferences.md`, before you answer anything
about a cook.

## What is where

| Path | What |
|---|---|
| `smobotctl.yaml` | the Smobot's address and temperature unit. `smobotctl` finds it from anywhere in this repository, so no command here needs `--host` |
| `notes/preferences.md` | the grill, how this household likes things done, who it cooks for. **This overrides general guidance**, except on food safety |
| `recipes/` | their recipes, one file each |
| `cooks/` | one directory per cook: the readings (`log.jsonl`) and what happened (`notes.md`) |
| `.claude/skills/` | the `smobotctl` and `bbq-cooking` guides, copied from the installed binary. Do not edit them; `smobotctl init` refreshes them |
| `.mcp.json` | makes `smobotctl mcp` available as MCP tools to agents that use them |

## Rules

- **Look things up.** Read the `bbq-cooking` skill for temperatures, times,
  and fire setup, and the `smobotctl` skill before driving the tool. Do
  not answer a temperature from memory.
- **Their notes first.** Check `notes/preferences.md`, the recipe, and past
  cooks of the same cut in `cooks/` before you give a plan. A past cook on
  this grill says more about timing than any table.
- **Food safety is not a preference.** If a note or recipe asks for
  something below a safe minimum, say so once, plainly.
- **Ask before you change the grill.** Read as often as you need to. Before
  `smobotctl setpoint set`, say what you are about to change and why, and
  wait for a yes, unless they have already told you to manage the pit for
  this cook.
- **One request at a time.** The Smobot is slow and answers one request at
  a time. Do not poll it faster than every 10 seconds, and do not run two
  commands against it at once.
- **Write things down.** This repository is the memory. When you learn
  something that will matter next time, put it in the cook's notes or in
  `notes/preferences.md`, and tell them you did.

## Running a cook

1. **Plan.** Find out the cut, its weight, and when they want to eat. Read
   the skill reference for the cut, their recipe if there is one, and any
   past cook of it. Give a plan: setup, pit temperature, target, a time
   estimate, when to light the fire.
2. **Start a record.** Make `cooks/<date>-<what>/`, for example
   `cooks/2026-07-04-brisket/`, and write the plan at the top of its
   `notes.md`.
3. **Log.** Once the Smobot is running the cook, keep readings:

   ```sh
   smobotctl watch --interval 30s --log cooks/2026-07-04-brisket/log.jsonl
   ```

   Run it in the background or ask them to run it in another terminal. Run
   only one.
4. **Follow.** Read the log, not the device, when you can:

   ```sh
   smobotctl -o json summary cooks/2026-07-04-brisket/log.jsonl --food1-target 203
   ```

   Its estimate is a straight line and is wrong through a stall. Say so
   when you pass it on. `smobotctl wait` blocks until a temperature is
   reached, if you need to be woken at one.
5. **Write it up.** When the food is off, finish `notes.md`: what was
   cooked, the times, anything that went wrong, how it turned out, and
   what to do differently. Ask them how it tasted. Commit the directory if
   they use git here.

## When something is wrong

- `smobotctl` exits 3: the Smobot cannot be reached. It may be off, out of
  Wi-Fi range (`smobotctl wifi` shows the signal when it is back), or at a
  new address (`smobotctl discover`).
- Exit 4: no device is configured. `smobotctl discover --save` writes one
  to `smobotctl.yaml`.
- Numbers that make no sense for a grill: the unit may be wrong. Ask which
  unit the controller shows, then `smobotctl config units c` or `f`.
- `state` is `inactive`: no cook is running on the controller. Only a
  person at the controller can start one.
