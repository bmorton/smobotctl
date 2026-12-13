# Setting up smobotctl: instructions for an AI agent

You are an AI agent, and the person you are working with has asked you to
set up smobotctl for them by following this page. smobotctl is a
command-line tool for the Smobot kamado and BBQ damper controller. It
talks to the device over the local network, with no account or login.

There are two parts. **Part 1** installs the tool and connects it to their
Smobot. **Part 2** sets up a cooking repository: a directory holding their
settings, recipes, preferences, and a record of every cook, for you to work
in with them. Do Part 1 only if that is all they asked for.

## Ground rules

- Run commands on the person's own computer, in their shell, as them. Never
  use `sudo`.
- Do not change the grill. Nothing on this page needs
  `smobotctl setpoint set`, and you should not run it during setup.
- The Smobot is slow and answers one request at a time. Run one smobotctl
  command at a time and allow each up to 30 seconds.
- Ask the person when a step says to ask. Do not guess an IP address, a
  temperature unit, or a preference.
- If a step fails, show them the error and what you tried. Do not work
  around it by other means.

## Part 1: install and connect

### 1. Install

Check whether it is already there:

```sh
smobotctl version
```

If it prints a version, go to step 2. Otherwise install it, by whichever of
these suits the machine:

- **Linux or macOS.** The install script downloads the latest release,
  checks it against the release's checksums, and puts the binary in
  `~/.local/bin`. Read it first if you want to see what it does; it is
  short.

  ```sh
  curl -fsSL https://smobotctl.bmorton.dev/install.sh | sh
  ```

- **With Go installed**, on any system:

  ```sh
  go install github.com/bmorton/smobotctl/cmd/smobotctl@latest
  ```

- **Windows without Go.** Download the `windows` zip for the machine from
  <https://github.com/bmorton/smobotctl/releases/latest>, unpack it, and put
  `smobotctl.exe` in a directory on `PATH`.

Then run `smobotctl version` again. If the command is not found, the
install directory is not on `PATH`: the script prints the line to add, and
`go install` uses `$(go env GOPATH)/bin`. Tell the person what you added
and to which file.

### 2. Find the Smobot

The Smobot must be powered on and joined to their Wi-Fi.

```sh
smobotctl -o json discover
```

- **One device found:** use its `host`.
- **None found:** ask the person for the Smobot's IP address (its own menu
  shows it), or which network it is on if it is on a separate one, and try
  `smobotctl -o json discover --subnet <CIDR>`. Do not scan networks they
  have not named.
- **Several found:** ask which is which.

If you are doing Part 2, do not save the device yet; Part 2 saves it in
the repository. If you are stopping after Part 1, save it for their user
account:

```sh
smobotctl config add grill <host>
```

### 3. Check a reading and the unit

```sh
smobotctl --host <host> status
```

Show them the output. The Smobot reports bare numbers and does not say
whether they are Fahrenheit or Celsius, and smobotctl assumes Fahrenheit.
Ask which unit their controller shows. If Celsius, and you are stopping
after Part 1:

```sh
smobotctl config units c
```

`inactive` with dashes for the temperatures is normal when no cook is
running.

### 4. Install the guides (Part 1 only)

If you are stopping after Part 1 and the person uses Claude Code, install
the two guides that ship with smobotctl so that later sessions have them:

```sh
smobotctl skill install
```

For any other agent, `smobotctl skill show` and
`smobotctl skill show bbq-cooking` print them.

**If Part 1 is all they asked for, stop here** and tell them: what you
installed and where, the Smobot's address, the unit, and that
`smobotctl status` now works. Point them at
<https://smobotctl.bmorton.dev/docs/>.

## Part 2: a cooking repository

### 5. Create it

Ask where they want it. Suggest `~/cooking` if they have no preference.
If the directory already holds files, say so and ask before going on;
`init` never replaces a file that exists, but they should know.

```sh
smobotctl --host <host> init <dir>
```

Add `--units c` before `init` if their Smobot is set to Celsius.

### 6. Check that it works from inside

```sh
cd <dir>
smobotctl config path     # should print <dir>/smobotctl.yaml
smobotctl status          # no --host needed here
```

### 7. Read how to work there

Read `<dir>/AGENTS.md` now and follow it from here on. It tells you where
things go and what to ask before touching the grill. The guides are in
`<dir>/.claude/skills/`.

### 8. Fill in their preferences

Open `<dir>/notes/preferences.md` and interview the person to fill it in.
Keep it short: a few questions at a time, and skip what they do not care
about. Cover at least:

- the grill (make, model, and size) and what the Smobot is fitted to
- the charcoal and wood they usually have
- accessories: heat deflector, extra racks, cast iron, pizza stone
- how they like steak, chops, and poultry done
- how many people they usually cook for, and any allergies
- whether they cook for anyone pregnant, elderly, very young, or
  immunocompromised

Write their answers in their own words. Leave a heading empty if they
have nothing to say for it.

### 9. Recipes, if they have any

Ask whether they have recipes they would like kept here. If they paste or
point to some, save each as its own file in `<dir>/recipes/`, as written.
Do not rewrite a recipe or correct its temperatures; if one is below a
safe minimum, say so once.

### 10. Git, if they want it

Ask whether they want the directory in git. If yes:

```sh
cd <dir>
git init
git add .
git commit -m "Start cooking notes"
```

Do not create a remote or push anywhere unless they ask. If they plan to
publish it, mention that `smobotctl.yaml` holds an address on their home
network, which is harmless but theirs to leave out.

### 11. Hand over

Tell them, briefly:

- where the repository is, and that they start an agent in that directory
  to use it
- that `smobotctl status` works anywhere inside it
- that running `smobotctl init` there again after an upgrade refreshes the
  guides and changes nothing else
- one thing to try, such as "I have a pork shoulder and want to eat at 6
  tomorrow. Plan it."

## If something goes wrong

| What you see | What it means | What to do |
|---|---|---|
| `smobotctl` exits 3 | the Smobot cannot be reached | check that it is powered on and on the same network; ask for its address |
| exits 4 | no device is selected | pass `--host`, or run the command inside the repository |
| `discover` finds nothing | it is on another network, or off | ask for the address or the subnet |
| temperatures that make no sense for a grill | the unit is wrong | ask which unit the controller shows |
| the install script says "no release for" | unsupported system | use `go install`, or tell the person |

More: <https://smobotctl.bmorton.dev/docs/> and
<https://smobotctl.bmorton.dev/llms.txt>.
