---
name: smobotctl
description: Monitor and control a Smobot kamado/BBQ damper controller from the command line with smobotctl. Use when asked to check grill, pit, or food probe temperatures, watch a cook, change the grill setpoint, or find a Smobot on the network.
---

# smobotctl

`smobotctl` talks to a Smobot grill controller over the local network. No cloud
account, no authentication: you need the device's IP address and to be on the
same network.

For what the numbers should be (pit and internal temperatures, timing, when a
cut is done, how to set up the fire), use the `bbq-cooking` skill:
`smobotctl skill show bbq-cooking`.

If you have this server's MCP tools instead of a shell (`status`,
`set_setpoint`, `wifi`, `discover`, `cook_summary`, `read_guide`), everything
below still applies: the tools return the same fields as `-o json`, and a
failed call's message starts with the error code from the table at the end
(`inactive: ...`, `unreachable: ...`). There is no `wait` tool; poll `status`
no faster than every 30 seconds.

## Rules that matter

1. **Always pass `-o json`.** The JSON is the stable contract; text output is
   for humans and may change. Results go to stdout, errors to stderr as
   `{"error":{"code","message","hint"}}`.
2. **Check the exit code.** `0` ok, `1` other error, `2` bad usage,
   `3` device unreachable, `4` no device selected or bad config,
   `5` the device refused or did not apply a change, `6` a `wait` deadline
   passed.
3. **The device is slow.** One request can take up to ~17 seconds. The default
   `--timeout` is 30s. Do not lower it, do not run commands against the same
   device in parallel, and do not poll faster than every 10 seconds.
4. **`null` means not reported**, not zero: an unplugged food probe, the damper
   while inactive. Never treat `null` as a temperature.
5. **Units are an assumption.** The device reports bare numbers in whatever
   unit was chosen on its own controls. smobotctl cannot detect it; the `units`
   field in every result (`"f"` or `"c"`) is what smobotctl was told
   (`--units`, or the saved device's setting; default `f`). If readings look
   wrong by that margin (a grill at 110 when smoking), ask the user which unit
   their Smobot shows.
6. **Changing the setpoint changes a live fire.** Only do it when the user
   asked for that temperature. Use `--dry-run` if you want to show them first.

## A cooking repository

`smobotctl init [dir]` sets a directory up to be worked in with an agent:
`smobotctl.yaml` (the device, so no command there needs `--host`),
`AGENTS.md`, these skills under `.claude/skills/`, `.mcp.json`,
`notes/preferences.md`, `recipes/`, and `cooks/`. It never replaces a file
that exists (the skills excepted), so it is safe to run again after an
upgrade. JSON result: `dir`, `config`, `created`, `skipped`, `skills`.

If you are working in such a repository, its `AGENTS.md` says how: read
`notes/preferences.md` and past cooks in `cooks/` before planning, keep each
cook's readings in `cooks/<date>-<what>/log.jsonl` (`watch --log` creates the
directory), and write up `notes.md` when it is done.

## Selecting the device

In order of precedence: `--host <ip>` (or `SMOBOT_HOST`), `--device <name>`
(or `SMOBOT_DEVICE`) for a saved device, then the default saved device.

```sh
smobotctl -o json discover                 # scan the local networks for Smobots
smobotctl -o json discover --save          # ...and save what is found
smobotctl -o json discover --subnet 10.0.30.0/24   # device on another VLAN
smobotctl config add patio 192.168.1.50    # save by hand
smobotctl -o json config list
```

The saved devices live in a config file. If the working directory, or one
above it, holds a `smobotctl.yaml`, that file is the config and the user's own
is not read; `--config` (or `SMOBOTCTL_CONFIG`) overrides both.
`smobotctl -o json config path` says which file is in effect.

Exit `4` with code `no_device` means nothing is selected: run `discover` or ask
the user for the IP. An empty `devices` list from `discover` is exit `0`; try
`--subnet` for other networks before giving up.

## Reading

```sh
smobotctl -o json status
```

```json
{
  "host": "192.168.1.50",
  "timestamp": "2026-07-04T18:30:00Z",
  "units": "f",
  "state": "active",
  "grill_temp": 229,
  "setpoint": 250,
  "food1_temp": 203,
  "food2_temp": null,
  "control_error": 21,
  "damper_percent": 52,
  "lid_open": false,
  "cook_time": "01:23:45",
  "cook_time_seconds": 5025,
  "pid": {"p": 12, "i": 34, "d": 0, "kp": 80, "ki": 60, "kd": 100},
  "raw": {"...": "the device's untouched payload"}
}
```

- `state`: `active` (controlling the damper towards `setpoint`) or `inactive`
  (powered on, no cook running). While inactive, `setpoint` is only a stored
  value and `lid_open`, `damper_percent`, `control_error` are `null`.
- `control_error` is `setpoint - grill_temp` as the controller sees it. It is
  not a fault code.
- `damper_percent`: 0 closed, 100 fully open.
- `cook_time` has read `00:00:00` on every device observed so far; do not rely
  on it for elapsed time. Track time yourself from `timestamp`.

## Watching

```sh
smobotctl -o json watch --interval 30s             # NDJSON, one status per line
smobotctl -o json watch --interval 30s --count 10  # stop after 10 readings
```

Each stdout line is one compact status object. A failed poll writes an error
object to stderr and polling continues; after `--max-failures` (default 5)
consecutive failures it exits `3`.

## Keeping a record, and asking how the cook is going

Start a logging watch at the beginning of a cook and leave it running in the
background. `summary` then answers "how is it going" and "when will it be
done" from the log, without touching the device.

```sh
smobotctl watch --log brisket.jsonl --interval 30s > /dev/null &
smobotctl -o json summary brisket.jsonl --food1-target 203
```

```json
{"readings": 412, "skipped_lines": 0, "units": "f",
 "start": "2026-07-04T08:00:00Z", "end": "2026-07-04T11:26:00Z", "duration_seconds": 12360,
 "grill": {"min": 71, "max": 262, "avg": 247.3, "last": 251, "setpoint": 250,
           "in_range_percent": 93.1, "tolerance": 15},
 "food1": {"first": 41, "last": 158, "max": 158, "rate_per_hour": 9.5, "target": 203,
           "reached": false, "eta_seconds": 17052, "eta": "2026-07-04T16:10:12Z"},
 "food2": null,
 "damper": {"avg": 34.2, "last": 28},
 "lid_open_readings": 3}
```

- `--log` appends, so restarting the watch continues the same file. Use one
  file per cook.
- `rate_per_hour` is the rise over the last `--window` (default 30m); `null`
  with under 5 minutes of history.
- **Treat `eta` as a rough guide and say so.** It is a straight line from the
  recent rate. Before and during the stall (roughly 150-170°F / 65-77°C in a
  brisket or pork butt) the rate collapses and the ETA runs hours long or goes
  `null`; it becomes useful once the temperature is climbing again. Never
  promise a serving time from it.
- `in_range_percent` is the share of active readings within `--tolerance`
  (default 15) degrees of the setpoint: how steady the fire has been.
- A probe that never read is `null`. `summary -` reads the log from stdin.

## Waiting for something to happen

`wait` blocks until a condition holds, then prints the reading that satisfied
it and exits `0`. Prefer it to a polling loop of your own.

```sh
smobotctl -o json wait --food1 203 --deadline 14h      # ready to probe for tenderness
smobotctl -o json wait --grill-within 10 --for 10m --deadline 1h   # pit settled at setpoint
smobotctl -o json wait --any --food1 203 --grill-below 200 --deadline 14h  # done, or fire dying
```

```json
{"met": true, "elapsed_seconds": 5412,
 "conditions": [{"condition": "food1 >= 203°F", "met": true}],
 "status": {"...": "the same object as `status`"}}
```

| Flag | Holds when |
|---|---|
| `--food1 T`, `--food2 T` | that probe reads at or above T |
| `--grill-above T`, `--grill-below T` | the pit is at or above / at or below T |
| `--grill-within N` | the pit is within N degrees of the setpoint |
| `--state active\|inactive` | the controller is in that state |
| `--lid-open` | the lid is reported open |

- All conditions must hold, unless `--any`.
- `--for 10m` requires them to hold continuously that long: use it to ignore
  a blip.
- **Always pass `--deadline`.** A `null` reading never satisfies a condition,
  so waiting on an unplugged probe would never return. At the deadline it
  exits `6` with code `deadline`; stdout still has the last reading, with
  `met: false`. With `--any`, check `conditions` to see which one fired.
- Run it in the background if you have other work; it is one long-lived
  process making one request per `--interval` (default 15s).

## Changing the setpoint

```sh
smobotctl -o json setpoint get
smobotctl -o json setpoint set 225          # in the device's unit
smobotctl -o json setpoint set 107c         # converted if the device is in °F
smobotctl -o json setpoint set 250 --dry-run
```

```json
{"host": "192.168.1.50", "units": "f", "requested": 225, "previous": 250,
 "setpoint": 225, "sent": true, "verified": true, "dry_run": false}
```

What to know:

- It only works while `state` is `active`. Otherwise it exits `5` with code
  `inactive` and sends nothing. A cook cannot be started or stopped remotely:
  the user has to do that on the Smobot itself.
- The device says "OK" to everything, so smobotctl reads the setpoint back.
  `verified: true` is the only proof it took. Exit `5` with code `not_applied`
  means the device now reports something else (the message says what).
- Use multiples of 5 within 100-800°F (38-427°C); the device rounds or clamps
  anything else, which shows up as `not_applied`.
- A bare number is in the device's unit. Add `f` or `c` when the user gave you
  a unit, so a mismatch is converted rather than sent raw.

## When something else is already polling

If `smobotctl serve` is running (ask, or try `curl -s localhost:9464/status`),
read from it instead of the device: `/status` returns the latest reading in
the same JSON as `status`, with HTTP 503 and the last good reading if the
device has stopped answering. Check `timestamp` to see how fresh it is. This
keeps you from competing with the poller for a device that serves one request
at a time. Setpoint changes still go to the device with `setpoint set`.

## Connection trouble

```sh
smobotctl -o json wifi
```

```json
{"host": "192.168.1.50", "connected": true, "ssid": "backyard",
 "signal_dbm": -61, "encryption": "WPA2_PSK"}
```

When the device is slow or polls fail now and then, check `signal_dbm`:
around -50 is excellent, below about -75 is weak, and a Smobot at the far end
of a garden often is. The figure is from the device's last scan, so it can be
stale, and `null` if that scan missed its own network. `--networks` adds the
other networks it saw. This is read-only; smobotctl cannot change the
device's Wi-Fi.

## Practising without a grill

`smobotctl simulate` serves a simulated Smobot with a running cook, with the
real device's quirks. Use it to try a command or test an automation before
pointing it at a live fire; never mistake its readings for the user's grill.

```sh
smobotctl simulate --speed 60 --food1 40 &          # an hour of cook per minute
smobotctl --host 127.0.0.1:8266 -o json status
```

`--inactive` starts it with no cook running, which is how to see the
`inactive` refusal. It runs until killed.

## What it cannot do

Not available on the device's local API, so not in smobotctl: starting or
stopping a cook, food probe alarms, ramp/timer programs, PID tuning, Wi-Fi
setup, cook history. Tell the user rather than improvising with `raw`.

`smobotctl raw [path]` sends a request to `/ajax/<path>` and prints the body
untouched (default path `smobot`). Use it to show the user the device's raw
payload when a reading looks wrong; do not use it to probe for write endpoints.

## Errors

| exit | code          | meaning                                   | what to do |
|------|---------------|-------------------------------------------|------------|
| 2    | `usage`       | bad flag, argument, or temperature         | fix the command; `smobotctl <cmd> --help` |
| 3    | `unreachable` | no answer within `--timeout`              | retry once; then `discover` (the IP may have changed) or ask if it is powered on |
| 4    | `no_device`   | no host given and none saved              | `discover --save`, or ask for the IP |
| 4    | `config`      | config file unreadable                    | show the user the message |
| 5    | `inactive`    | setpoint refused: no cook running         | tell the user to start the cook on the device |
| 5    | `not_applied` | device did not take the requested value   | report what it reports; retry with a multiple of 5 in range |
| 5    | `rejected`    | device returned an HTTP error             | show the user the message |
| 6    | `deadline`    | `wait --deadline` passed first            | read the last status from stdout; report progress, decide whether to wait again |

`smobotctl --help` and `smobotctl <command> --help` describe every flag.
