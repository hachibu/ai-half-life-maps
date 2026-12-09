---
title: Make swimmable water a world brush with a ! texture over a bed deeper than a player; leave 4 units or less to the ledge or give steps
area: geometry
tags: [venicecanal]
source: venicecanal swimmable canal (replaces the old rule that mapcheck rejects water in clip hulls)
---

## What happened

The first canal used a translucent func_illusionary over a 24-unit wading bed, because `mapcheck structure` rejected
water contents (-3) in the clip hulls (`clip child`). That meant no real water: no swimming, no sound, no waterlevel.

## Why

The compiler makes a world brush with a `!` texture real water in every hull, which is what the engine wants. The
checks were the ones that were wrong: they accepted only empty and solid. They now accept water too (`bspfile`
`ContentsWater`), the walker lets players wade and swim through it (`walker.WaterExit`), and the renderer draws it
see-through, unlit and fogged from below.

## Rule

- Build water as one big world brush with a `!` texture (`!VWATER`), from the bed to the surface. Solid brushes win
  where they overlap it (steps, piers), so carve nothing.
- Make the water deeper than a standing player (72) if players should swim, and keep the surface in open air (a
  swimmer's eyes under water for 12 s start to drown).
- A swimmer can climb out onto a ledge at most about `walker.WaterExit` (4) above the surface; anything higher needs
  steps whose lowest tread is under the surface (the canal's landings). Routes may swim: the walker sinks to the bed
  and rises over anything while its waist is wet.
- Spawns must be dry (`mapcheck placements` says IN WATER); pickups may be in water.
- Water faces are not lit (the compiler leaves them); don't budget light samples for them.
