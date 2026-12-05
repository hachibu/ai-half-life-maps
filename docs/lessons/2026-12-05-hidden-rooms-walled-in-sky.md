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
