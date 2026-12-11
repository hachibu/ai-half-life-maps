---
title: Build cover from solid world brushes at least 72 tall; clip brushes and studio models stop players, not bullets or sight
area: geometry
tags: [justincon_2026]
source: JustinCon rink snowbank (a friend's 18-match bot playtest found the rink the deadliest crossing)
---

## What happened

A playtest asked for cover on the rink's southwest approach. The cheap ways to add a solid prop here (a studio
model inside a CLIP box) cost no leafs, but a CLIP brush only exists in the player hulls (1 to 3). Bullets,
grenades' line checks and bots' sight traces use the point hull (0), so they pass straight through it: the prop
would look like cover and not be cover.

## Why

The engine traces bullets and sight in hull 0, and CLIP and studio models aren't in it. Every brush in hull 0
splits the open space around it into more leafs, and JustinCon is near the 8,192 limit.

## Rule

Make cover from world brushes (or a solid brush entity) in hull 0, at least 72 units tall if it should hide a
standing player. Budget its leafs: angled hulls in the open cost more than axial boxes (the two-lump snowbank cost
21; one lump 12). Free them from scenery nobody walks on, and measure with the generate/CSG/BSP loop.
