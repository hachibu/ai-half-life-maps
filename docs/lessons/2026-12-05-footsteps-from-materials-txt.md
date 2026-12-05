---
title: Footstep sounds come from texture names in Half-Life's materials.txt; name textures after its entries
area: textures
tags: [justincon_2026]
source: JustinCon's fun pack (snow that crunches); entries from Greg Kennedy's Half-Life materials gallery
---

## What happened

Every surface in the map sounded like concrete underfoot: snow, wood floors, the plane's metal floor.

## Why

The game picks a footstep (and bullet impact) sound by matching the first 12 characters of the texture's name
against `sound/materials.txt`; anything not listed is concrete. A map can't ship its own list (the file is the
game's, and the client reads its own copy), but a map's own WAD can use the names that are listed.

## Rule

Name a texture after an entry of the type you want (https://greg-kennedy.com/hl_materials lists them): dirt
(snow, sandbags) `OUT_SND1`, `OUT_DIRT1`, `OUT_GRVL1`, `OUT_SNBAG`; wood `OUT_WD`; metal `SILO2_P2`; tile
`FIFTIES_F01`, `C1A2_FLR1`, `C1A0_LABFLR`; grate `GRATE1`. Keep the constant's name descriptive (`texSnow`) and
say why the value is odd.
