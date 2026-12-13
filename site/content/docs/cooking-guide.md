---
title: The cooking guide
description: "The bbq-cooking skill that ships with smobotctl: pit and internal temperatures, timing, wrapping and resting, and how to light and run a Big Green Egg."
weight: 6
---

smobotctl carries a second guide that has nothing to do with commands:
`bbq-cooking`, a reference for the cooking itself. It is written for an
AI agent to read before it answers a question such as "when should I
wrap this?", and it reads well enough for a person. It works without a
Smobot too.

```sh
smobotctl skill show bbq-cooking
smobotctl skill show bbq-cooking --file references/beef.md
```

## What is in it

| File | Covers |
|---|---|
| [`SKILL.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/SKILL.md) | how to plan a cook, and the rules that hold for all of them |
| [`temperatures.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/temperatures.md) | safe minimum temperatures and doneness for everything |
| [`beef.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/beef.md) | brisket, short ribs, chuck, tri-tip, prime rib, steaks, burgers |
| [`pork.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/pork.md) | butt and shoulder, ribs, loin, tenderloin, chops, belly, ham, sausage |
| [`poultry.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/poultry.md) | chicken whole and in parts, turkey, duck |
| [`lamb-and-game.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/lamb-and-game.md) | lamb leg, rack, shoulder, and chops; venison, boar, and other game |
| [`seafood.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/seafood.md) | fish, salmon, shrimp, scallops, lobster, shellfish |
| [`techniques.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/techniques.md) | direct and indirect heat, reverse sear, the stall, wrapping, resting, probe placement, wood, planning back from a serving time |
| [`grills/big-green-egg.md`](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/grills/big-green-egg.md) | lighting, setups, vent settings, shutdown, and safety on a Big Green Egg or another kamado, with and without a Smobot |

## Which grills

Most of the guide does not care what you cook on: a brisket is done when
it is done. Where the grill matters, in lighting it, setting it up, and
holding a temperature, the guide is written for the Big Green Egg and
other kamados, since that is what a Smobot fits.

Cook on something else? A guide for your grill is wanted. There is a
[template](https://github.com/bmorton/smobotctl/blob/main/skills/bbq-cooking/references/grills/TEMPLATE.md),
and [how to add one](https://github.com/bmorton/smobotctl/blob/main/CONTRIBUTING.md#adding-a-grill-guide)
is in the contributing guide.

## How far to trust it

{{< callout type="warning" >}}
This is general information, not professional food-safety advice. Its
safe minimum temperatures follow USDA FSIS. Check with a thermometer, and
against your local guidance, before you trust a table.
{{< /callout >}}

Every time in it is an estimate for planning: two cuts of the same weight
can finish hours apart. Cook to temperature and tenderness, not to the
clock.
