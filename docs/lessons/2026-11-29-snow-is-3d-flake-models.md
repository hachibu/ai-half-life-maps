---
title: Make snow 3-D flakes (mapkit.Snowfall models on env_sprites); every flake column must end inside solid
area: entities
tags: [justincon_2026]
source: Prairie Loop snow; the human's friend's map had 3-D model snow and looked better than our scrolling sheets
---

## What happened

Prairie Loop's snow went from env_sprite patches to crossing func_conveyor sheets with a scrolling texture. The
sheets fell continuously, but from any angle but straight on they read as flat panes, and edge-on they showed as
bright slabs. A friend's map used animated studio models full of single flakes, shown by stock env_sprites,
and the human preferred it.

## Why

An env_sprite can show a .mdl: the game plays its sequence from the client clock, so the flakes move with no
server cost, and each flake is real geometry with depth. A model is a fixed loop, though: each bone carries a
column of identical flakes spaced one loop's travel apart and snaps back when the loop wraps. That is invisible
except at the column's two ends: the lowest flake vanishes and the top one appears. A vanish in open air is a
visible blink, and a column whose path crosses a roof shows snow indoors.

## Rule

- Use `mapkit.Snowfall` (writes the models; `maps/justincon_2026/snow.go` is the example). Give it `End`: where a
  column may end hidden in solid (the ground's top layer above the shallowest room below, a roof slab), and
  `Bad`: rooms, the space under roofs and bridges, below the ground layer. It rejects columns that break them.
- Keep a bodypart under 2,048 vertices and a model under 128 bones (the writer checks), and chain flakes into
  long strips: the game makes one draw call per strip.
- The flakes are drawn fullbright (HL25 texture flag); older game builds light them from the floor under the
  entity.
- The renderer draws env_sprite .mdl files, so previews show the snow. To check motion, render one view at two
  times; to check the seam, compare the last keyframe with the first against the compiled BSP's solids.
- Every model of one framerate loops in step, so a whole storm renews at once (a visible pulse every loop). Split
  each patch of sky into several overlapping models (different seeds, a share of the flakes each) and give their
  env_sprites different `framerate`s (JustinCon: 3 layers, 0.83 to 1.19), so the loops drift apart.
