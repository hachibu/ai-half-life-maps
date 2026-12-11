---
title: Budget leafs before adding detail that repeats (every house, every pod); group decoration into big chunks
area: geometry
tags: [justincon_2026]
source: furniture for JustinCon's nine houses, after the two-story houses, Elite Comics, Taco Tower and the plane
---

## What happened

A first pass at furniture for the nine houses (35 brushes each: chair legs, cushions, cabinets, four chairs per
table) took the map from 7,672 to 8,730 leafs, over the 8,192 limit, and clipnodes to 31,393 of 32,767.

## Why

Each small brush costs about 3-4 BSP leafs, in the world or in a decoration entity, and anything built per house
costs it nine times. Decoration grouped in small chunks (`mapkit.Chunks(g.decor, 512)`) cost 432 more leafs than
the same brushes in 2048-unit chunks.

## Rule

- Before adding repeated detail, multiply: brushes per copy x copies x ~3.5 leafs, and compare with what's left
  (`/tmp`-style quick check: generate, csg, bsp, `mapcheck structure`; seconds, no lighting).
- Prefer one brush with a detailed texture (a table side showing a shelf of magazines) over several small brushes.
- Keep decoration in 2048-unit chunks. Distant scenery (the hills) can be coarser to free room.
- Leave a few hundred leafs of headroom for the next change.
- To make room, trade scenery for it: the hills' cell size (coarser terrain), hill pines as studio models, and fewer
  street pines, Christmas trees and snowmen freed about 960 leafs for the shops (#173) without touching anything
  players use. Free leafs from scenery nobody walks on before cutting rooms.
- Brush models that move (a `func_tank`, a train) count too, and their brushes can't become a studio model: a
  second copy of the tower turret cost about 78 leafs, and its two decorative barrel rings alone 32 per gun
  (#226). Put the fixed parts (a swivel post) in a studio model inside an invisible clip box, and keep a moving
  model's trim to what reads from a distance.
- Non-solid scenery out in the open is the best place to look: turning JustinCon's 21 brush hill pines into a
  studio model (three sizes) freed 360 leafs, after two earlier rounds had deleted pines for 20 to 40 each.
