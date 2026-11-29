---
title: Shape props from convex hulls (mapkit Hull), not stacked boxes; keep the solid part simple and the trim decoration
area: geometry
tags: [justincon_2026]
source: the human found JustinCon's houses and cars boxy and fake; the 90s minivan
---

## What happened

Cars made of three boxes, and houses as plain boxes, looked fake. Cars with a chamfered hull body, a raked glass
cabin, ten-sided wheels and small trim (lights, bumpers, mirrors, plates), and houses with eaves, gutters, frames,
shutters and porches, read as real at a glance.

## Why

The eye reads silhouette first: slopes, chamfers and round wheels. `mapkit.Hull` builds one convex brush from any
set of points, so a sloped hood or a tapered cabin costs one brush. Many small solid boxes cost clipnodes and
leafs, and snag players.

## Rule

- Body shapes: one `Hull` per convex part (body, cabin, roof cap, each wheel), solid, so players get honest cover.
- Trim (lights, seams, rails, mirrors, plates, frames): thin decoration boxes in `g.decor`.
- Snow on top: pass a top texture to `Hull` (faces pointing up get it).
- Check the leafs line after adding props in bulk; repeat a prop by calling a function, not by copying brushes.
