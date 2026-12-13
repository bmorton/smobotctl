---
title: Using smobotctl
description: "How to install and use smobotctl, the command-line tool for the Smobot kamado and BBQ damper controller."
linkTitle: Documentation
breadcrumbs: false
# The pages below are one level deep, so a breadcrumb would only repeat
# the heading under it.
cascade:
  params:
    breadcrumbs: false
---

smobotctl is a command-line tool for the [Smobot](https://smobot.com)
kamado and BBQ damper controller. It talks to the device over your local
network: no cloud account and no login, only the device's IP address.

It is pre-1.0. Reading works on real hardware; changing the setpoint has
not been tried on a live cook yet.

{{< cards >}}
  {{< card link="getting-started" icon="play" title="Getting Started" subtitle="Install it, find your Smobot, take a reading." >}}
  {{< card link="agent-setup" icon="chat-alt" title="Set Up with an Agent" subtitle="One prompt to install it and set up a cooking repository." >}}
  {{< card link="cooking" icon="fire" title="Through a Cook" subtitle="Watch, log, wait, summarize, change the setpoint." >}}
  {{< card link="repository" icon="folder-open" title="A Cooking Repository" subtitle="Settings, recipes, and cook records in one place, for an agent to work in." >}}
  {{< card link="agents" icon="sparkles" title="Agents and Scripts" subtitle="JSON, exit codes, skills, and the MCP server." >}}
  {{< card link="cooking-guide" icon="book-open" title="The Cooking Guide" subtitle="Temperatures, timing, and grill setup, for people and agents." >}}
  {{< card link="monitoring" icon="chart-bar" title="Metrics" subtitle="One poller, shared: Prometheus and JSON." >}}
  {{< card link="device" icon="chip" title="The Device" subtitle="What the Smobot can and cannot do over the network." >}}
  {{< card link="reference" icon="terminal" title="Command Reference" subtitle="Every command and flag." >}}
  {{< card link="https://github.com/bmorton/smobotctl/releases/latest" icon="download" title="Releases" subtitle="Binaries for Linux, macOS, and Windows." >}}
{{< /cards >}}

Something wrong, or missing from these pages?
[Open an issue](https://github.com/bmorton/smobotctl/issues).
