---
name: bbq-cooking
description: Plan and run cooks on a grill or smoker - pit temperatures, target internal temperatures, timing, wrapping, and resting for beef, pork, poultry, lamb, game, and seafood, plus fire setup and lighting (Big Green Egg and other kamados in detail). Use when asked what temperature to cook or pull a meat at, how long a cook will take, how to set up or light the grill, or to plan or supervise a cook, including with a Smobot controller and smobotctl.
---

# BBQ cooking

Guidance for planning a cook and seeing it through: what temperature to run
the grill at, what internal temperature the food is done at, roughly how long
it takes, and how to set up the fire.

## How to use this skill

1. **Find out what you need to know.** The cut and its weight or thickness;
   what grill; when they want to eat; how they like it done (for steaks,
   chops, lamb, fish). Ask only for what the answer depends on.
2. **Look the cut up** in the reference for its category (below). Do not
   answer temperatures from memory when the reference covers the cut.
3. **Give a plan, not a table.** Grill setup, pit temperature, target internal
   temperature, a time estimate, when to wrap if at all, how long to rest, and
   when to light the fire to hit their serving time.
4. **State both units** only if the user's unit is unknown; otherwise use
   theirs. References give °F with °C in brackets.

| Read | For |
|---|---|
| [references/temperatures.md](references/temperatures.md) | safe minimum temperatures and doneness levels for everything; read this for any "what temp is X done" question |
| [references/beef.md](references/beef.md) | brisket, short ribs, chuck, tri-tip, prime rib, steaks, burgers |
| [references/pork.md](references/pork.md) | butt/shoulder, ribs, loin, tenderloin, chops, belly, ham, sausage |
| [references/poultry.md](references/poultry.md) | chicken (whole, spatchcock, parts, wings), turkey, duck |
| [references/lamb-and-game.md](references/lamb-and-game.md) | lamb leg, rack, shoulder, chops; venison, boar, and other game |
| [references/seafood.md](references/seafood.md) | fish fillets and steaks, salmon, shrimp, scallops, lobster, shellfish |
| [references/techniques.md](references/techniques.md) | direct vs indirect, reverse sear, the stall, wrapping, resting and holding, probe placement, wood, planning backwards from a serving time |
| [references/grills/big-green-egg.md](references/grills/big-green-egg.md) | lighting, setups, vent settings, shutdown, and safety on a Big Green Egg or other kamado, with and without a Smobot |
| [references/grills/README.md](references/grills/README.md) | any other grill: what carries over, and how to contribute a guide |

## Rules

- **Cook to temperature, not time.** Every time in these references is an
  estimate for planning. Two briskets of the same weight can finish hours
  apart. Say so when you give a time.
- **Never go below a safe minimum without saying so.** Poultry and ground
  meat are not negotiable: 165°F (74°C) and 160°F (71°C). For whole cuts
  where people commonly eat below the USDA figure (medium-rare steak, lamb,
  salmon), give the temperature they asked for and note once that it is below
  the USDA minimum. Be firmer if they mention cooking for someone pregnant,
  elderly, very young, or immunocompromised.
- **Tough cuts are done when tender, not at a number.** Brisket, pork butt,
  short ribs, and shoulder are safe long before they are edible. The target
  range tells you when to start probing; "the probe slides in like butter" is
  the finish line.
- **Account for carryover.** Food keeps cooking after it comes off: about
  5°F (3°C) for steaks and chops, 5-10°F (3-6°C) for roasts and whole birds,
  more after a hot sear. Pull temperatures in the references already allow
  for it.
- **Keep food out of the danger zone.** Between 40°F and 140°F (4-60°C) for
  no more than 4 hours in total, 2 hours for leftovers on the table. This is
  why big birds are not smoked at 225°F and why a long rest happens in a
  cooler, not on the counter.
- **Do not invent specifics.** If a cut or grill is not covered, reason from
  the nearest covered one and say that is what you are doing.

## Which grill

Most of this does not depend on the grill: a pork butt wants the same pit and
internal temperatures everywhere. The grill matters for lighting, how to get
indirect heat, how to hold a temperature, and how fast it recovers.

- If the user has not said, assume a **Big Green Egg** or similar kamado, and
  say you are assuming it when the instructions depend on it.
- For a Big Green Egg or other kamado, use
  [references/grills/big-green-egg.md](references/grills/big-green-egg.md).
- For anything else (kettle, offset, pellet, gas, drum), use the principles in
  [references/grills/README.md](references/grills/README.md), tell the user
  there is no dedicated guide for their grill yet, and mention that
  contributions are welcome:
  <https://github.com/bmorton/smobotctl/blob/main/CONTRIBUTING.md#adding-a-grill-guide>.

## Supervising a cook with a Smobot

If the grill has a Smobot controller and `smobotctl` is available, use the
`smobotctl` skill for the commands (or its MCP tools: `status`,
`set_setpoint`, `cook_summary`). What the readings mean for the cook:

| Reading | Cooking meaning |
|---|---|
| `setpoint` | the pit temperature from the plan. Change it only when the plan calls for it (e.g. raising the heat to crisp skin) or the user asks |
| `grill_temp` | pit temperature at the grill probe. Within about 10°F (5°C) of the setpoint is on target; kamados drift |
| `food1_temp`, `food2_temp` | internal temperature. Compare with the pull temperature from the reference |
| `damper_percent` | how hard the controller is working. Stuck at 100 with the pit falling means the fire is short of fuel or air (ash, bottom vent); at 0 with the pit above setpoint means too much air is getting in (bottom vent too far open, leaky lid) and only time will bring it down |
| `lid_open` | someone is looking. Expect the pit to dip, then overshoot a little |

- Poll every 30-60 seconds at most; a cook changes slowly. To be told when
  something happens, use `smobotctl wait` with a deadline instead of polling:
  food at its pull temperature, pit settled, or pit falling.
- At the start of a long cook, start `smobotctl watch --log <file>` in the
  background. `smobotctl summary <file> --food1-target <pull temp>` then gives
  pit stability, the food's rate of rise, and a rough ETA whenever the user
  asks how it is going. The ETA is a straight-line guess: unreliable until
  the stall is over.
- **The stall is normal.** A brisket or butt sitting at 150-170°F (65-77°C)
  for hours is evaporative cooling, not a problem. Do not raise the setpoint
  to push through unless the user is short on time; see
  [references/techniques.md](references/techniques.md).
- Tell the user when: a food probe reaches its pull temperature, or the range
  where they should start probing for tenderness; the pit has been more than
  25°F (15°C) off the setpoint for 15 minutes; a probe reads `null` that was
  reading before.
- The Smobot only moves a damper. It cannot light the fire, add fuel, or
  start a cook; those are the user's hands. It also cannot cool a kamado that
  has overshot, so bring the pit up to temperature from below.
- Units: check the `units` field. If readings look off by the °F/°C margin,
  ask the user which unit their controller shows before advising anything.
