---
title: Build furniture and props as one studio model with a few invisible clip boxes, not as brushes
area: geometry
tags: [justincon_2026]
source: the band room, arcade room and tunnel makeover (#184)
---

## What happened

The first band room was built from brushes (drums, amps, stage, sofa) and cost about 1300 clipnodes. The map had
about 2300 left of the 32767 limit, so three rooms of that kind would not have fitted. Decor brushes still cost
clipnodes even when nothing needs to collide with them.

## Why

Every brush adds hull nodes whether or not it is solid, and the limit is on the compiled BSP, not on how much the room
looks like. A studio model (`.mdl` on an `env_sprite`) costs none; only the clip boxes that stop players cost.

## Rule

- Put props in a studio model and block the player with a few `texClip` boxes round each group, never one per prop.
- Keep signs thin and fitted to the wall (about 10 clipnodes each); measure with the leafs script before and after.
- A named light gets a lightstyle, and GoldSrc allows 64: count the named light groups before adding more, and give a
  flicker lamp a fixed unnamed light with `"style" 10` (an explicit style on a named light turns the room dark).
