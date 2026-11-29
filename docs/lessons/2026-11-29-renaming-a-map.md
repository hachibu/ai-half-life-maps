---
title: Renaming a map renames every asset with the map's name in it; replace whole words and grep for leftovers
area: workflow
tags: [justincon_2026]
source: Prairie Loop -> JustinCon -> justincon_2 -> justincon_2026
---

## What happened

The map was renamed three times. Each time the folder, the .bsp, the zip, the sky, the sound and model folders,
the sprites, the walkthrough video and the README links all carry the name. A plain search-and-replace of
`justincon_2` also hit `justincon_2_burst.spr` and turned a docs path into `build/justincon_2_2/`.

## Why

The map's name is the prefix of its assets so they never clash with another map's in the player's `valve/`
folder. Many of them are built from the name in code, and some are written out literally.

## Rule

- `git mv maps/<old> maps/<new>`, then replace the old name only as a whole word (`\b`), then grep for the old
  name followed by `_` and fix those by hand (sprites, video).
- The title players see is worldspawn `message` (and `map.toml`, the README heading); the file name is what they
  type after `map`. Ask which the human means.
- Run `make readme` (links and the maps table), build, test and look at a few views; tell the human the old
  install stays as a separate map.
