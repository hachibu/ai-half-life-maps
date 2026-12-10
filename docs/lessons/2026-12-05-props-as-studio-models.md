---
title: Round props out in the open cost hundreds of leafs as brushes; make them studio models
area: geometry
tags: [justincon_2026]
source: JustinCon's snowmen (four brush snowmen took the map from 8,001 to 8,517 leafs; as models, 7,657), then its street furniture and Christmas lights
---

## What happened

Three more brush snowmen (sphere hulls, a hat, arms) took the map over the 8,192 leaf limit, breakable or not.
Rebuilding all four as one studio model each, inside an invisible func_breakable box, took the map 344 leafs under
where it started.

## Why

A many-sided brush standing in open ground splits the world's BSP around every face, and as a brush entity it gets
its own tree and clipnodes. A studio model shown by an env_sprite costs no leafs and no clipnodes.

## Rule

- Make round or detailed outdoor props studio models (`mapkit.StudioModel`, shown by an env_sprite with
  rendermode 0). Their normals all point up, so bake shading into the texture coordinates per vertex.
- To make one breakable, put an invisible box round it (func_breakable, rendermode 2, renderamt 0) whose `target`
  switches the env_sprite off.
- The preview renderer draws normal-mode models opaque and skips invisible brush entities.
- Street furniture and light strings are the same: a lamp, a garbage can, a stop sign or a string of bulbs is a model
  (`propmodel.go`, `xlightmodel.go`) with an invisible solid box (one func_wall for all the poles). A fullbright
  texture (`mapkit.MDLFullbright`) makes bulbs and lantern glass glow at night; give every triangle one palette
  index, because the game interpolates the index across a triangle. For a blinking string, give each colour its own
  bone and park the colour that is off far below the world in that frame.

On scenery hills outside the fence, a studio model can sample darkness below its origin. JustinCon uses five-sided non-solid brush pines there, with a baked minimum on the needles. Check the shaded sides in a compiled view and count the added leafs.
