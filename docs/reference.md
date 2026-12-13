# NAME

smobotctl - monitor and control a Smobot grill controller over the local network

# SYNOPSIS

smobotctl

```
[--config]=[value]
[--device|-d]=[value]
[--help|-h]
[--host|-H]=[value]
[--output|-o]=[value]
[--timeout]=[value]
[--units|-u]=[value]
[--version|-v]
```

# DESCRIPTION

smobotctl talks to the HTTP API a Smobot serves on your LAN; no cloud
account is involved. Point it at a device with --host (or SMOBOT_HOST), or
save one with `smobotctl discover --save` or `smobotctl config add`.

Every command accepts -o json for stable, machine-readable output.
Agents: run `smobotctl skill show` for a usage guide.

**Usage**:

```
smobotctl [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]
```

# GLOBAL OPTIONS

**--config**="": path to the config file (default: smobotctl.yaml here or in a directory above,
else the user config dir; see `config path`)

**--device, -d**="": name of a device saved in the config file

**--help, -h**: show help (default: false)

**--host, -H**="": IP or hostname of the Smobot (overrides --device and the config file)

**--output, -o**="": output format: text or json (default: text)

**--timeout**="": per-request timeout; the device can take many seconds to answer (default: 30s)

**--units, -u**="": unit the device is set to, f or c; it cannot be detected (default: config, else f)

**--version, -v**: print the version (default: false)


# COMMANDS

## status

show the current grill, probe, and damper readings

**--help, -h**: show help (default: false)

### help, h

Shows a list of commands or help for one command

## watch

poll the device and print a line per reading

**--count, -n**="": stop after this many readings (0 = until interrupted) (default: 0)

**--help, -h**: show help (default: false)

**--interval, -i**="": time between polls (default: 15s)

**--log**="": also append each reading to this file as NDJSON

**--max-failures**="": give up after this many consecutive failed polls (0 = never) (default: 5)

### help, h

Shows a list of commands or help for one command

## wait

block until the cook reaches a condition

**--any**: finish when any one condition holds, instead of all (default: false)

**--deadline**="": give up after this long and exit 6 (0 = wait forever) (default: 0s)

**--food1**="": food probe 1 is at or above this temperature

**--food2**="": food probe 2 is at or above this temperature

**--for**="": the conditions must hold continuously for this long (default: 0s)

**--grill-above**="": the pit is at or above this temperature

**--grill-below**="": the pit is at or below this temperature

**--grill-within**="": the pit is within this many degrees of the setpoint (default: 0)

**--help, -h**: show help (default: false)

**--interval, -i**="": time between polls (default: 15s)

**--lid-open**: the controller reports the lid open (default: false)

**--max-failures**="": give up after this many consecutive failed polls (0 = never) (default: 5)

**--state**="": the controller is in this state: active or inactive

### help, h

Shows a list of commands or help for one command

## summary

summarize a cook from a log written by `watch --log`

**--food1-target**="": estimate when food probe 1 reaches this temperature

**--food2-target**="": estimate when food probe 2 reaches this temperature

**--help, -h**: show help (default: false)

**--tolerance**="": degrees from the setpoint that still count as in range (default: 15)

**--window**="": how far back the rate of rise looks (default: 30m0s)

### help, h

Shows a list of commands or help for one command

## setpoint

read or change the grill target temperature

**--help, -h**: show help (default: false)

### get

print the current setpoint

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### set

change the setpoint

**--dry-run**: show what would be sent without sending it (default: false)

**--force**: send even if the controller is inactive or the value is outside the device's 100-800°F range (default: false)

**--help, -h**: show help (default: false)

**--no-verify**: do not read the setpoint back after sending (default: false)

#### help, h

Shows a list of commands or help for one command

### help, h

Shows a list of commands or help for one command

## discover

scan the local network for Smobots

**--connect-timeout**="": how long to wait for each address to accept a connection (default: 1.5s)

**--help, -h**: show help (default: false)

**--save**: add the devices found to the config file (default: false)

**--subnet**="": CIDR to scan instead of the local subnets (repeatable)

### help, h

Shows a list of commands or help for one command

## wifi

show the Wi-Fi network the device is on and its signal strength

**--help, -h**: show help (default: false)

**--networks**: also list every network the device saw in its last scan (default: false)

### help, h

Shows a list of commands or help for one command

## config

manage saved devices and preferences

**--help, -h**: show help (default: false)

### list, show

show the saved devices and preferences

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### path

print the config file location

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### add

save a device under a name

**--default**: make this the default device (default: false)

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### remove, rm

forget a saved device

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### use

choose the default device

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### units

set the unit assumed for devices that do not record their own

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### help, h

Shows a list of commands or help for one command

## init

set up a directory to keep settings, recipes, and cook records in, for work with an agent

**--force**: replace files that exist (never smobotctl.yaml) (default: false)

**--help, -h**: show help (default: false)

**--name**="": name to save the --host device under (default: grill)

**--no-skills**: do not write the guides to .claude/skills (default: false)

### help, h

Shows a list of commands or help for one command

## raw

send a request to the device's /ajax/ API and print the response body

**--content-type**="": Content-Type for --data (default: application/x-www-form-urlencoded)

**--data**="": request body, sent form-encoded (e.g. setpoint=225) as the device expects

**--help, -h**: show help (default: false)

**--method, -X**="": HTTP method (default GET, or POST with --data)

### help, h

Shows a list of commands or help for one command

## simulate

run a simulated Smobot to try commands against

**--ambient**="": starting pit temperature (default: 70)

**--food1**="": starting food probe 1 temperature (unplugged if not set) (default: 0)

**--food2**="": starting food probe 2 temperature (unplugged if not set) (default: 0)

**--help, -h**: show help (default: false)

**--inactive**: start with no cook running, like a device not on a grill (default: false)

**--latency**="": delay every response, to imitate the device's slow server (default: 0s)

**--listen**="": address to serve on (default: 127.0.0.1:8266)

**--setpoint**="": starting setpoint (default: 250)

**--speed**="": simulated seconds per real second (60 = an hour per minute) (default: 1)

### help, h

Shows a list of commands or help for one command

## skill

print or install the guides for AI agents

**--help, -h**: show help (default: false)

### list

list the skills in this binary and their files

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### show

print a skill's SKILL.md, or one of its reference files

**--file**="": print this file from the skill instead of SKILL.md

**--help, -h**: show help (default: false)

**--llms**: print the llms.txt overview instead (default: false)

#### help, h

Shows a list of commands or help for one command

### install

write skills to a skills directory

**--dir**="": skills directory to install into

**--help, -h**: show help (default: false)

#### help, h

Shows a list of commands or help for one command

### help, h

Shows a list of commands or help for one command

## mcp

serve the device and the cooking guides to an AI agent over MCP (stdio)

**--help, -h**: show help (default: false)

### help, h

Shows a list of commands or help for one command

## serve

poll the device and share the readings over HTTP (Prometheus metrics, JSON)

**--help, -h**: show help (default: false)

**--interval, -i**="": time between polls (default: 30s)

**--listen**="": address to serve on (default: 127.0.0.1:9464)

### help, h

Shows a list of commands or help for one command

## version

print version information

**--help, -h**: show help (default: false)

### help, h

Shows a list of commands or help for one command

## help, h

Shows a list of commands or help for one command
