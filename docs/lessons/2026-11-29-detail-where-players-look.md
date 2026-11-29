---
title: Draw walked-on ground and close-up props at about one texel per unit, with real detail; keep coarse scales for surfaces players don't approach
area: textures
tags: [justincon_2026]
source: Prairie Loop textures compared with a friend's generated map; the human preferred its sharper materials
---

## What happened

Prairie Loop's ground used 128-px textures at scale 3-4 (one texel per 3-4 units) and its LAN keyboards were a
16-px patch of beige noise. A friend's generated map, with 256-px road at scale 1.3 and a keyboard drawn key by
key, looked clearly better at player eye height. Ours read as blurry noise up close.

## Why

Coarse scales were chosen to save light samples, but GoldSrc puts a light sample every 16 texels, so ground at
scale 1 costs little: Prairie Loop went from 246k to 310k samples (limit 800k) and lighting took 16 s longer.
What a player sees at their feet and on desks matters most; plain noise has nothing to look at at any scale.

## Rule

- Ground players walk on: 256-px tiles at scale 1, drawn to tile without seams (`textures.TileNoise` wraps), with shapes, not just noise: tyre tracks worn to asphalt, slush patches.
- Props seen up close (keyboards, signs): draw the object and fit the texture to the face (`keyboardTex`).
- Keep coarse scales for big surfaces players don't get near (sky-facing walls, far fields), and check
  `make test`'s light-sample line after changing scales.
- Draw new textures with their own generator (`textures.Seeded(name)`) and wrapping noise (`textures.TileNoise`);
  the shared kit has helpers for wood, concrete, siding, fabric, brushed metal and plaster (`textures/detail.go`).
- Replacing a texture that drew from a shared generator (`tx.RNG`, `prng`)? Run the old drawing first and discard
  it, or every texture after it changes.
