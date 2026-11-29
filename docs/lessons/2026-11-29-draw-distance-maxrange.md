---
title: Set worldspawn MaxRange past the map's longest sightline, or far walls smear into a hall of mirrors
area: entities
tags: [battleaxecombatleague, justincon_2026]
source: hall of mirrors on BattleAxe's upper deck; the long JustinCon street and the hills
---

## What happened

On BattleAxe's upper deck the far side of the arena smeared (hall of mirrors). The previews looked fine.

## Why

GoldSrc stops drawing at the far clip plane, `sv_zmax`, which the map sets with worldspawn `MaxRange` (default
4096). Anything further isn't drawn and the screen keeps the last frame's pixels there. The preview renderer
didn't clip at all, so it couldn't show the problem (it does now, from MaxRange).

## Rule

- Set `MaxRange` in worldspawn to the longest distance a player can see, plus some margin: 8192 for the arena,
  12288 for JustinCon with its hills (corner to corner of the sky shell).
- Raising it costs nothing on a closed map, where VIS already culls; it matters where big open areas see far.
- When a player reports smearing far away, check MaxRange against the sightline before anything else.
