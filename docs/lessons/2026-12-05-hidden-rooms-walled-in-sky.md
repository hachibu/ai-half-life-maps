---
title: Hide a secret room in the sky: wall its outside in sky texture
area: geometry
tags: [justincon_2026]
source: JustinCon's secret level
---

## What happened

The arcade cabinet's secret level needed a sealed room no one could see or reach from town.

## Why

A sealed box anywhere inside the sky shell is a separate room. Faces textured `sky` draw the sky behind them, so
from town (looking up, with the sky behind it) the room is invisible.

## Rule

Build a secret room as six boxes high above play, textured `sky` outside and the room's own textures inside
(`Sides`). Reach it only by teleport, and give it a teleport back. Keep it clear of anything moving through
the sky (the plane's loop).

## Update (issue 147)

A secret room high in the sky was still seen from the street in game, whatever the renderer showed. Put it below
every floor instead (under the town, inside the sky shell, which reaches down past it): nothing is above it, so no
line of sight reaches it. Sky faces don't seal a leak: a sky-walled room outside the shell leaks, so keep it
inside the shell.
