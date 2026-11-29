---
title: Build scenery players can't reach as func_illusionary with zhlt_noclip, chunked big, and watch the leafs count
area: geometry
tags: [justincon_2026]
source: snowy hills around JustinCon 2026
---

## What happened

The hills around JustinCon 2026 are about a thousand terrain triangles. In the world they blew MAX_MAP_CLIPNODES; as func_illusionary they still did, because hlcsg builds clip hulls for brush entities too; chunked by 256 units they blew MAX_MAP_MODELS. Even when it built, the map's leafs went from 5,686 to 7,583 of 8,192.

## Why

Every brush entity has its own BSP tree, and its leafs count against the map's limit. Every solid brush adds clipnodes. `mapkit.Chunks` groups by cell size, not by count, so small cells over a big area make hundreds of entities.

## Rule

- Scenery behind clip walls or fences: `func_illusionary` with `"zhlt_noclip" "1"` (no clipnodes), in `Chunks` of about 2048 units (a handful of entities).
- Keep terrain coarse (384-unit cells) and far textures at coarse scale (light samples).
- Read the leafs line in `make test` after adding scenery or lots of decoration: decoration's illusionary chunks have their own leafs too.
- Put player clip (`CLIP`) at the edge of the playable area when the world extends past it.
