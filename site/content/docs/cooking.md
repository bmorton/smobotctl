---
title: Through a cook
description: "Watch a cook with smobotctl: a line per reading, a log, a summary with a rough ETA, waiting for a temperature, and changing the setpoint."
weight: 2
---

The commands you use while something is on the grill.

## Watch

```console
$ smobotctl watch --interval 30s
06:14:02  active    grill 186°F  set 225°F  food1 48°F   food2 -      damper 100% lid closed
06:14:32  active    grill 204°F  set 225°F  food1 48°F   food2 -      damper 71%  lid closed
06:15:02  active    grill 219°F  set 225°F  food1 49°F   food2 -      damper 44%  lid closed
```

It prints a line per reading until you stop it with Ctrl-C, or after
`--count` readings. The default interval is 15 seconds; the device is
slow, so there is nothing to gain below 10.

## Keep a log

The Smobot keeps no history that smobotctl can read, so smobotctl keeps
its own. `--log` appends every reading to a file, one JSON object per
line:

```sh
smobotctl watch --interval 30s --log brisket.jsonl
```

## Summarize

```console
$ smobotctl summary brisket.jsonl --food1-target 203
Cook    6h10m0s over 741 readings, from Dec 13 06:14
Grill   226°F now, 186°F-241°F, setpoint 225°F
        within 15°F of setpoint 97% of the time
Food 1  171°F now, from 48°F, +6.4°F/h
        203°F in about 5h0m0s (17:24) at this rate
Damper  28% now, 33% average
Lid     open in 4 readings
```

It can be run while `watch` is still writing the file.

{{< callout type="warning" >}}
The estimate is a straight line from the recent rate of rise. Large cuts
slow down or stop rising for hours partway through a long cook, so treat
it as a rough guide and expect it to be wrong before and during that
stall.
{{< /callout >}}

## Wait for something

`wait` polls until a condition holds, prints the reading that satisfied
it, and exits 0, so that the next command can be the alert:

```sh
smobotctl wait --food1 203 --deadline 14h && say "brisket is ready to probe"
```

| Flag | Holds when |
|---|---|
| `--food1`, `--food2` | a food probe is at or above a temperature |
| `--grill-above`, `--grill-below` | the pit is at or past a temperature |
| `--grill-within 10` | the pit is within that many degrees of the setpoint |
| `--state active` | the controller is in that state |
| `--lid-open` | the controller reports the lid open |

All the conditions you give must hold, or any one of them with `--any`.
`--for 10m` asks that they hold continuously for that long, which is how
to tell a settled pit from one passing through.

With `--deadline`, `wait` gives up after that long and exits 6. A probe
that is not plugged in never satisfies a condition, so set a deadline
when you wait on one.

## Change the setpoint

```console
$ smobotctl setpoint get
225°F

$ smobotctl setpoint set 250
setpoint on 192.168.1.50: 225°F -> 250°F (confirmed)
```

`225f` and `107c` also work, and are converted to the unit the device is
set to. `--dry-run` shows what would be sent without sending it.

Three things to know:

- **It needs a cook to be running.** The device ignores the change
  otherwise, and a cook can only be started on the controller itself.
- **The device says "OK" either way.** smobotctl reads the setpoint back
  afterwards and tells you, with exit code 5, if it did not stick.
- **Use multiples of 5**, between 100 and 800. That is what the device's
  own page allows.

{{< callout type="info" >}}
Changing the setpoint has not yet been tried on a live cook with a real
Smobot. If you try it, [say how it went](https://github.com/bmorton/smobotctl/issues).
{{< /callout >}}

## Check the Wi-Fi

A Smobot that keeps dropping off is often one with a weak signal by the
grill:

```console
$ smobotctl wifi
Smobot    192.168.1.50 (connected)
Network   backyard
Signal    -55 dBm (good)
Security  WPA2_PSK
```

This only reads. smobotctl never changes the device's network settings.
