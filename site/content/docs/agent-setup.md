---
title: Set up with an agent
description: "Paste one prompt into an AI agent and have it install smobotctl, find your Smobot, and set up a cooking repository for you."
weight: 2
---

If you use an AI coding agent such as Claude Code, it can do the setup
for you. Paste one of these prompts into it. Each points the agent at
[a page of instructions](/setup.md) written for it, which you can read
first.

## Everything: the tool and a cooking repository

```text {filename="Prompt"}
Set up smobotctl and a cooking repository for me by following the
instructions at https://smobotctl.bmorton.dev/setup.md. Do both parts.
Put the repository in ~/cooking.
```

The agent installs smobotctl, finds your Smobot, creates
[the repository](../repository), and then asks you about your grill and
how you like things done so that it can fill in your preferences. Change
`~/cooking` to wherever you want it.

## Only the tool

```text {filename="Prompt"}
Install smobotctl and connect it to my Smobot by following Part 1 of the
instructions at https://smobotctl.bmorton.dev/setup.md. Stop after Part 1.
```

## Only the repository

```text {filename="Prompt"}
I already have smobotctl installed. Set up a cooking repository for me in
~/cooking by following Part 2 of the instructions at
https://smobotctl.bmorton.dev/setup.md.
```

## What the agent will do

- **Install the tool** with the [install script](/install.sh), which
  downloads the latest release, checks it against the release's
  checksums, and puts it in `~/.local/bin`. It uses `go install` instead
  if you have Go. It does not use `sudo`.
- **Look for your Smobot** on the networks your computer is on. If it
  cannot find it, it asks you for the address.
- **Ask which unit** your controller shows, since the Smobot does not
  say.
- **Create the repository** with `smobotctl init`, and check that
  `smobotctl status` works inside it.
- **Interview you** to fill in `notes/preferences.md`, and save any
  recipes you give it.
- **Ask before** putting the directory in git. It does not push anywhere.

It is told not to change the grill's setpoint during setup.

## What you need

- A Smobot that is powered on and joined to your Wi-Fi.
- An agent that can run commands on your computer and fetch a web page.
  If yours cannot fetch pages, open [setup.md](/setup.md), copy all of
  it, and paste it in after your request.

## Without an agent

[Getting started](../getting-started) covers the same steps by hand.
