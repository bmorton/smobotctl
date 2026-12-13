---
title: smobotctl
description: "smobotctl is a command-line tool for the Smobot kamado and BBQ damper controller. It works over your local network, with no cloud account, for people at a terminal and for AI agents."
layout: hextra-home
---

<div class="smo-hero">
<div>
{{< hextra/hero-badge link="https://github.com/bmorton/smobotctl/releases/latest" >}}
  <span>Free and open source, MIT</span>
  {{< icon name="arrow-circle-right" attributes="height=14" >}}
{{< /hextra/hero-badge >}}
<div class="hx:mt-6"></div>
{{< hextra/hero-headline >}}
  Your Smobot, from&nbsp;the command&nbsp;line
{{< /hextra/hero-headline >}}
<div class="hx:mt-6"></div>
{{< hextra/hero-subtitle >}}
  Watch the pit, change the setpoint, and get told when the food is
  done. Over your own network, with no cloud account, by you or by
  an AI agent.
{{< /hextra/hero-subtitle >}}
<div class="smo-hero-actions">
{{< hextra/hero-button text="Get Started" link="docs/getting-started" >}}
<a class="smo-secondary" href="docs/agent-setup">Have an agent set it up</a>
</div>
<div class="smo-install">curl -fsSL https://smobotctl.bmorton.dev/install.sh | sh</div>
</div>
{{< terminal title="smobotctl" >}}
<span class="p">$</span> <b>smobotctl status</b>
Smobot     192.168.1.50 (active)
Grill      <em>219°F</em>
Setpoint   225°F
Food 1     <em>141°F</em>
Food 2     -
Damper     30%
Lid        closed
Cook time  04:12:30

<span class="p">$</span> <b>smobotctl setpoint set 250</b>
setpoint on 192.168.1.50: 225°F -> 250°F (confirmed)

<span class="p">$</span> <b>smobotctl wait --food1 203 --deadline 14h</b>
{{< /terminal >}}
</div>

{{< hextra/feature-grid >}}
  {{< hextra/feature-card icon="wifi" title="Local, no account" subtitle="It talks to the Smobot on your own network. All it needs is the device's address, and `discover` finds that." link="docs/getting-started" >}}
  {{< hextra/feature-card icon="fire" title="Follow a cook" subtitle="A line per reading, a log of the whole cook, and a summary: how steady the pit was and how fast the food is rising." link="docs/cooking" >}}
  {{< hextra/feature-card icon="bell" title="Wait for done" subtitle="Block until the food reaches a temperature, the pit settles, or the lid opens, then run whatever comes next." link="docs/cooking#wait-for-something" >}}
  {{< hextra/feature-card icon="sparkles" title="Made for agents" subtitle="JSON from every command, an MCP server, and `init`: a repository of your settings, recipes, and cooks for an agent to work in." link="docs/repository" >}}
  {{< hextra/feature-card icon="book-open" title="A cooking guide" subtitle="Pit and internal temperatures, timing, wrapping and resting, and how to light and run a Big Green Egg." link="docs/cooking-guide" >}}
  {{< hextra/feature-card icon="chart-bar" title="Metrics" subtitle="One poller for everything that wants a reading: Prometheus metrics, JSON status, and a health check." link="docs/monitoring" >}}
{{< /hextra/feature-grid >}}

<div class="smo-section">
<h2>One prompt to set it up</h2>
<p class="smo-lede">Paste this into Claude Code or another agent. It installs smobotctl, finds your Smobot, and builds a repository of your settings, recipes, and cooks to work from.</p>
</div>

<div class="smo-prompt">

```text
Set up smobotctl and a cooking repository for me by following the
instructions at https://smobotctl.bmorton.dev/setup.md. Do both parts.
Put the repository in ~/cooking.
```

<p><a href="docs/agent-setup">What the agent will do, and other prompts</a></p>
</div>

<div class="smo-section">
<h2>Through a cook</h2>
<p class="smo-lede">The same few commands from lighting the fire to taking the food off. No grill to hand? <code>smobotctl simulate</code> gives you one to try them on.</p>
</div>

<div class="smo-tabs">

{{< tabs >}}
{{< tab name="Watch" selected=true >}}
A line per reading until you stop it. Add `--log` to keep every reading in a file.

{{< terminal title="smobotctl watch" >}}
<span class="p">$</span> <b>smobotctl watch --interval 30s --log brisket.jsonl</b>
06:14:02  active    grill 186°F  set 225°F  food1 48°F   food2 -      damper 100% lid closed
06:14:32  active    grill 204°F  set 225°F  food1 48°F   food2 -      damper 71%  lid closed
06:15:02  active    grill 219°F  set 225°F  food1 49°F   food2 -      damper 44%  lid closed
06:15:32  active    grill <em>225°F</em>  set 225°F  food1 49°F   food2 -      damper 31%  lid closed
06:16:02  active    grill <em>225°F</em>  set 225°F  food1 50°F   food2 -      damper 30%  lid closed
{{< /terminal >}}
{{< /tab >}}
{{< tab name="Wait" >}}
`wait` returns when its condition holds, so the next command can be the alert. Exit code 6 says the deadline came first.

{{< terminal title="smobotctl wait" >}}
<span class="p">$</span> <b>smobotctl wait --food1 203 --deadline 14h && say "brisket is ready to probe"</b>
<i>… hours later …</i>
<em>reached after 11h42m10s: food1 >= 203°F</em>

<span class="p">$</span> <b>smobotctl wait --grill-within 10 --for 10m</b>   <i># the pit has settled</i>
<span class="p">$</span> <b>smobotctl wait --lid-open</b>                    <i># somebody is peeking</i>
{{< /terminal >}}
{{< /tab >}}
{{< tab name="Summary" >}}
From the log: how steady the pit was, how fast the food is rising, and a rough guess at when it gets there.

{{< terminal title="smobotctl summary" >}}
<span class="p">$</span> <b>smobotctl summary brisket.jsonl --food1-target 203</b>
Cook    6h10m0s over 741 readings, from Dec 13 06:14
Grill   226°F now, 186°F-241°F, setpoint 225°F
        within 15°F of setpoint 97% of the time
Food 1  171°F now, from 48°F, +6.4°F/h
        <em>203°F in about 5h0m0s (17:24) at this rate</em>
Damper  28% now, 33% average
Lid     open in 4 readings
{{< /terminal >}}
{{< /tab >}}
{{< tab name="JSON" >}}
Every command takes `-o json`. A reading the device is not reporting is `null`, never zero.

{{< terminal title="smobotctl -o json" >}}
<span class="p">$</span> <b>smobotctl -o json status | jq '{state, grill_temp, setpoint, food1_temp, food2_temp, damper_percent}'</b>
{
  "state": "active",
  "grill_temp": <em>226</em>,
  "setpoint": 225,
  "food1_temp": <em>171</em>,
  "food2_temp": null,
  "damper_percent": 28
}
{{< /terminal >}}
{{< /tab >}}
{{< tab name="With an agent" >}}
`init` sets up a directory with your settings, the guides, your recipes, and a record of every cook. Open an agent there and ask.

{{< terminal title="claude" >}}
<span class="p">$</span> <b>smobotctl init ~/cooking && cd ~/cooking</b>   <i># settings, guides, recipes, cook records</i>
<span class="p">$</span> <b>claude</b>

<span class="p">></span> <b>How is the brisket doing, and when should I wrap it?</b>
<i>  smobotctl -o json status
  read .claude/skills/bbq-cooking/references/beef.md
  read notes/preferences.md, cooks/2026-05-24-brisket/notes.md</i>
{{< /terminal >}}
{{< /tab >}}
{{< /tabs >}}

</div>

<p class="smo-note">smobotctl is an independent project. It is not affiliated with, endorsed by, or supported by Smobot or Big Green Egg; those names belong to their owners. The Smobot's local API is undocumented and may change with a firmware update.</p>
