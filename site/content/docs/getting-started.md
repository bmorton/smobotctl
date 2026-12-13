---
title: Getting started
description: "Install smobotctl, find the Smobot on your network, and take a first reading."
weight: 1
---

This takes you from nothing to a reading from your Smobot. It needs the
Smobot to be on your Wi-Fi, and a computer on a network that can reach it.

{{< callout type="info" >}}
Would you rather an AI agent did this for you?
[Give it one prompt](../agent-setup).
{{< /callout >}}

## 1. Install

{{< tabs >}}
{{< tab name="Linux and macOS" selected=true >}}
```sh
curl -fsSL https://smobotctl.bmorton.dev/install.sh | sh
```

[The script](/install.sh) downloads the latest release, checks it against
the release's checksums, and puts `smobotctl` in `~/.local/bin`. It does
not use `sudo`.
{{< /tab >}}
{{< tab name="With Go" >}}
```sh
go install github.com/bmorton/smobotctl/cmd/smobotctl@latest
```
{{< /tab >}}
{{< tab name="By hand" >}}
Download a binary for Linux, macOS, or Windows from the
[latest release](https://github.com/bmorton/smobotctl/releases/latest),
unpack it, and put `smobotctl` somewhere on your `PATH`. Each release
comes with checksums, a signature, and build provenance.
{{< /tab >}}
{{< /tabs >}}

```sh
smobotctl version
```

## 2. Find your Smobot

```sh
smobotctl discover --save
```

This scans the networks your computer is on and saves what it finds, so
that later commands need no address. If the Smobot is on another network,
such as a separate one for smart-home devices, name it:

```sh
smobotctl discover --subnet 10.0.30.0/24 --save
```

You can also skip the scan. The Smobot's own menu shows its IP address
once it has joined your Wi-Fi:

```sh
smobotctl config add patio 192.168.1.50     # save it under a name
smobotctl --host 192.168.1.50 status        # or name it each time
export SMOBOT_HOST=192.168.1.50             # or set it for the shell
```

## 3. Take a reading

```console
$ smobotctl status
Smobot     192.168.1.50 (active)
Grill      219°F
Setpoint   225°F
Food 1     141°F
Food 2     -
Damper     30%
Lid        closed
Cook time  04:12:30
```

A dash is a reading the device is not reporting, such as a probe that is
not plugged in. A Smobot that is not running a cook shows as `inactive`.

{{< callout type="info" >}}
The Smobot can take many seconds to answer, and answers one request at a
time. smobotctl waits up to 30 seconds and tries a read once more before
giving up.
{{< /callout >}}

## 4. If yours is set to Celsius

The Smobot reports bare numbers in whichever unit you chose on the
controller, with nothing to say which. smobotctl assumes Fahrenheit. If
yours is set to Celsius, say so once:

```sh
smobotctl config units c
```

## Without a grill

`simulate` serves a made-up Smobot from your own computer, with a simple
model of a cook behind it, so you can try everything here before the fire
is lit:

```sh
smobotctl simulate --speed 60 --food1 40 &
smobotctl --host 127.0.0.1:8266 watch
```

`--speed 60` runs an hour of cook in a minute.

## Next

- [Through a cook](../cooking): watching, logging, waiting, and changing
  the setpoint.
- [Agents and scripts](../agents): driving smobotctl from a script or an
  AI agent.
