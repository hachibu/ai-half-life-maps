---
title: Anything that looks like a barrier goes in the world, so routes walk around it like players do
area: geometry
tags: [justincon_2026]
source: the basement-stairs railing in the JustinCon houses
---

## What happened

A player couldn't get onto the basement stairs in the houses: a knee-high railing ran right up to the stair landing,
and the fridge stood 18 units from the landing, so there was no 32-unit-wide way in. The routes passed, straight
through the railing: it was decoration (`func_illusionary`), which the route check treats as air.

## Why

Players read a railing as a wall and walk around it (and an 18-unit gap is too narrow either way). The route check
can't know that a non-solid brush was meant to be a wall.

## Rule

- Railings, counters, fridges, dividers: solid (the world or `func_detail`), never decoration, so routes see them.
- Keep at least 48 units clear on the way to stairs and doors, not just the 32-unit player width.
- When a route turns a corner near furniture, give it a waypoint at the corner so it doesn't cut through.

For low cover beside a fixed teleport destination, check sightlines as well as movement. On JustinCon’s blue roof,
the vent should stop the line from the bridge crossbow to a crouching player at the landing. Trace the same line
at standing height, then walk both exits with a player hull.
