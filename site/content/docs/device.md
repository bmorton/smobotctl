---
title: The device
description: "What a Smobot can and cannot do over the local network, and what smobotctl does about its quirks."
weight: 8
---

The Smobot serves a small web page and an API on your network. Neither
is documented, so smobotctl is built from the device's own page and from
other people's clients. What is known, and how sure anyone is, is written
down in
[smobot-api.md](https://github.com/bmorton/smobotctl/blob/main/docs/smobot-api.md).

## What to expect

**It is slow.** An answer can take many seconds, and the device handles
one request at a time. smobotctl sends one request at a time, waits up to
30 seconds, and tries a read once more. Avoid pointing several pollers at
it at once: smobotctl, Home Assistant, and the phone app all count. To
share one, see [Metrics](../monitoring).

**It has no security.** The API has no password. Anyone on your network
can do what smobotctl does.

**It does not say which unit it is in.** See
[Getting started](../getting-started#4-if-yours-is-set-to-celsius).

**A setpoint change needs a running cook**, and the device answers "OK"
whether or not it took the value. See
[Through a cook](../cooking#change-the-setpoint).

## What it cannot do

The local API has no way to start or stop a cook, set a food probe
alarm, run a ramp program, tune the PID, or show history, so neither does
smobotctl. In place of history it keeps its own log, and in place of
alarms it has [`wait`](../cooking#wait-for-something).

## What smobotctl will not do

Some of the device's endpoints can knock it off your network or replace
its firmware. No smobotctl command uses them: none changes Wi-Fi
settings, sets the device's IP address, or touches firmware updates, and
`wifi` only reads. The one way to reach them is to name one yourself
with `raw`, below.

## The cloud

Smobot also has a cloud service, mySMOBOT, behind a login. smobotctl does
not use it. The
[roadmap](https://github.com/bmorton/smobotctl/blob/main/docs/PLAN.md)
covers what it would add and why it has been left out so far.

## Looking for yourself

`raw` prints the device's answer exactly as it came:

```sh
smobotctl raw            # the status payload, /ajax/smobot
smobotctl raw <path>     # another path under /ajax/
```

If your Smobot reports something smobotctl gets wrong, that output in
[an issue](https://github.com/bmorton/smobotctl/issues) is the most
useful thing you can send.
