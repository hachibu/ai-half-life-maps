---
title: For see-through cutouts (crowds, fences, foliage) use a `{` texture keyed on pure blue, with rendermode 4
area: textures
tags: [battleaxecombatleague]
source: the BattleAxe crowd looked like people painted on a brick
---

## What happened

The BattleAxe crowd was painted on solid blocks. The human said it looked like people painted on a brick. As
cut-out silhouettes on a single sheet, with the stands visible between heads, it reads as a crowd.

## Why

GoldSrc has 1-bit transparency for textures whose name starts with `{`: the last palette entry, which must be
pure blue (0, 0, 255), is drawn as a hole. It only takes effect on a brush entity with rendermode 4 (solid) and
renderamt 255.

## Rule

- Name the texture `{NAME`, paint the see-through parts exactly (0, 0, 255), and keep that colour out of the
  rest of the art (the WAD writer puts it at index 255).
- Put the brushes in an entity (`func_wall` or `func_illusionary`) with `rendermode 4`, `renderamt 255`.
- Edges are hard (no partial alpha): draw shapes with clear outlines; avoid thin anti-aliased detail.
