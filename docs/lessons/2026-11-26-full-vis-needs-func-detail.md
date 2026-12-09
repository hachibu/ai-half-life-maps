---
title: Keep full VIS fast: build walls, floors and roofs as single big brushes, and let SplitDetail make the rest func_detail
area: geometry
tags: [battleaxecombatleague, justincon_2026, venicecanal]
source: this session (Nov 26); venicecanal (Dec 9)
---

## What happened

Full VIS on prairieloop was heading for ~40 minutes (7,326 portals); with small brushes moved to func_detail it took 0.15 s (677 portals). BattleAxe went from 8+ minutes to ~20 s.

venicecanal did it again: every railing, step and parapet was a world brush, so full VIS ran over 7 minutes and a foreground build looked like a 20-minute hang. A final `SplitDetail(world, 256)` over each zone cut it to seconds, but then hlbsp leaked: the 140-unit-wide, 200-unit-thick quay slabs have only one side of 256 or more, so they became detail and left a hole in the floor. A span of 128 kept them structural.

## Why

VIS works on the spaces structural brushes carve out. Every small structural brush (a step, a lamp, a seat) cuts more spaces and portals; func_detail brushes are still solid and lit but VIS ignores them.

## Rule

Write the map's big walls, floors and roofs as single brushes so `mapkit.SplitDetail` keeps them structural (two sides >= 256 units); everything smaller becomes func_detail automatically. A detail brush can't seal the map: if hlbsp reports a leak, the sealing piece was too small. Full VIS taking minutes means a map lost its detail split: check this before anything else. Call `SplitDetail` once per zone, as the last step of its Build (see `finish` in maps/venicecanal/helpers.go); use a smaller span (128) if narrow floors or quays are leaking.
