# Cooks

One directory per cook, named `<date>-<what>`:

```
cooks/
  2026-07-04-brisket/
    log.jsonl   readings from `smobotctl watch --log`
    notes.md    the plan, what happened, how it turned out
```

Record a cook:

```sh
smobotctl watch --interval 30s --log cooks/2026-07-04-brisket/log.jsonl
```

Look back at one:

```sh
smobotctl summary cooks/2026-07-04-brisket/log.jsonl
```

Past cooks are the best guide to the next one: they are on your grill,
with your charcoal, in your weather.
