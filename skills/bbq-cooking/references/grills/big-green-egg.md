# Big Green Egg (and other kamados)

Written for the Big Green Egg. Kamado Joe, Primo, Vision, and other ceramic
kamados work the same way; part names differ (the Egg's *convEGGtor* is a
"heat deflector" or "plate setter" elsewhere).

What makes a kamado different: thick ceramic that holds heat for hours and an
almost airtight body. It is very efficient and very steady, and it is slow to
cool down. **Always come up to your target temperature from below.** An Egg
that has overshot by 100°F (55°C) can take an hour to come back.

## Fuel

- **Lump charcoal only.** Briquettes make too much ash and can choke the
  airflow on a long cook.
- **Never lighter fluid or self-lighting charcoal.** The ceramic absorbs it
  and flavours food for many cooks afterwards.
- Before each cook, stir the leftover lump so ash falls through the grate,
  and clear the ash from the bottom if it is near the vent. Leftover lump is
  fine to reuse; top it up.
- Fill level: to the top of the fire box for anything long; a long low cook
  cannot be refuelled without taking everything apart. For a short hot cook,
  half that is plenty. A full load runs 12-18 hours at 250°F (120°C).
- Smoking wood: bury two to four chunks through the lump so they catch in
  turn.

## Lighting

1. Open the bottom vent fully. Open the dome.
2. Light the lump with a fire starter cube, an electric starter, or a torch.
   - Low and slow: light **one** spot, in the centre.
   - Roasting or searing: light two or three spots.
3. Leave the dome open about 10 minutes, until a patch of lump the size of a
   fist is glowing.
4. Put in the convEGGtor and grid if cooking indirect (below). Close the
   dome.
5. Top vent open. Watch the thermometer climb.
6. **Start closing the vents when you are 25-50°F (15-30°C) below the
   target**, and creep up on it.
7. Wait for the temperature to hold steady for 10-15 minutes and for the
   smoke to turn thin and bluish before the food goes on. Allow 30-45 minutes
   from match to food for low and slow, 15-25 for a hot cook; more in cold or
   wind.

## Setups

| Setup | How | For |
|---|---|---|
| Direct | grid over the coals, no convEGGtor | steaks, burgers, chops, shrimp, vegetables |
| Indirect | convEGGtor **legs up**, grid on the legs; drip pan on the convEGGtor | everything low and slow, roasts, whole birds |
| Two-zone | half-moon deflector (EGGspander or similar) covering half, or lump banked to one side | sear then finish; thick chops; chicken pieces |
| Raised direct | grid lifted to the level of the gasket | chicken pieces, anything fatty that flares |

A drip pan under a long cook keeps fat off the convEGGtor, where it would
burn and smoke. Put spacers (foil balls, the ceramic feet) under it so the
drippings do not scorch. Water in the pan is not needed: a kamado holds
moisture well.

## Holding a temperature by hand

The bottom vent is the coarse control, the top vent the fine one. Small
moves, then wait 10-15 minutes before moving again. These are starting points
for a Large; every Egg and every load of charcoal differs.

| Target | Bottom vent | Top vent |
|---|---|---|
| 225-275°F (107-135°C) | about a finger's width, 1/4-1/2 in (6-12 mm) | barely cracked |
| 325-375°F (165-190°C) | about 1 in (25 mm) | a quarter to half open |
| 400-450°F (205-230°C) | about 2 in (50 mm) | half open or more |
| 600°F+ (315°C+) searing | fully open | fully open, or cap off |

If it overshoots: close both vents most of the way and wait. Do not open the
dome to "let heat out"; that feeds the fire.

## With a Smobot

The Smobot sits on the chimney in place of the top vent and holds the pit
temperature by moving its own damper. It has no fan. It controls a fire by
limiting air, so it can only slow a fire down, and the fire has to be sized
right to begin with.

- **Bottom vent**: Smobot's guidance is about **half open for setpoints below
  300°F (150°C), fully open above**. If the pit runs over the setpoint with
  the damper already closed (`damper_percent` 0), close the bottom vent
  further: more air is getting in than the fire needs.
- **Light a small fire** for low and slow: one spot. Close the dome with the
  Smobot fitted, start the cook on the controller, and let it bring the pit
  up. A big fire lit with the dome open will blow straight past a low
  setpoint.
- **Grill probe**: clip it to the grid a few inches from the food, over the
  convEGGtor rather than over a gap where it sees the coals directly.
- **Opening the dome**: the controller has optional lid-open detection that stops it
  from over-reacting to the sudden drop. Keep openings short anyway.
- **Searing**: at 600°F+ (315°C+) there is nothing for a controller to do.
  Check the Smobot's manual for its temperature limits before leaving it on
  the Egg for a hot sear; if in doubt, take it off and use the regular top
  vent.
- **Setpoint changes** during a cook can be made from `smobotctl` (see the
  `smobotctl` skill); starting the cook cannot, it is done on the controller.
- A kamado will not cool quickly, so lower a setpoint well before you need
  the lower temperature and raise one freely.

Follow the Smobot's own instructions where they differ from this page.

## Safety

- **Burp the Egg.** Above about 350°F (175°C), or any time the vents have
  been nearly closed on a hot fire, lift the dome an inch or two (3-5 cm) for
  a few seconds before opening it fully. A starved fire given a rush of air
  can flash back at you.
- The outside gets hot enough to burn. Keep it clear of walls, railings, and
  awnings, and on a non-combustible surface or in its nest or table.
- Never use water on the fire: thermal shock can crack ceramic.
- Do not leave a hot Egg with the dome open and unattended.

## Shutting down

Close the bottom vent and put the ceramic cap on (or close the top vent
fully). The fire goes out for lack of air within 15-30 minutes and the
unburnt lump is there for next time. The Egg stays hot for hours. If a Smobot
is fitted, end the cook on the controller and follow its instructions for
removing or covering it.

## Upkeep that affects cooking

- **Clean burn**: when the inside is caked or anything smells rancid, run it
  at 600°F (315°C) for an hour with the convEGGtor in, then let it cool
  completely on its own.
- **Gasket**: a worn or scorched gasket leaks air and makes low temperatures
  hard to hold. If the Egg will not settle below 275°F (135°C) with the vents
  nearly shut, suspect the gasket or the band alignment.
- **Dome thermometer**: check it in boiling water once a season and turn the
  nut on the back to correct it. It reads the dome, not the grate.
- **Ash**: a blocked fire grate is the usual reason a fire dies overnight.

## Sizes, for planning what fits

| Egg | Grid diameter | Roughly fits |
|---|---|---|
| MiniMax | 13 in (33 cm) | one chicken, 4 burgers |
| Medium | 15 in (38 cm) | one pork butt, a small brisket flat |
| Large | 18.25 in (46 cm) | a packer brisket (draped or trimmed), 2 butts, 3 racks of ribs flat, a 20 lb (9 kg) turkey |
| XL | 24 in (61 cm) | 2 briskets, 4-5 butts, 6+ racks |
| 2XL | 29 in (74 cm) | catering |

A brisket longer than the grid can be draped over a rib rack or an upturned
bowl for the first hours; it shrinks to fit.
