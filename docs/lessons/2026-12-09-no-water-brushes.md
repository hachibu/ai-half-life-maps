---
title: Don't use water textures (!name) or func_water: mapcheck rejects water contents in clip hulls; make shallow water a translucent func_illusionary
area: geometry
tags: [venicecanal]
source: venicecanal (make test failed with "clip child")
---

## What happened

The canal was a brush with a `!` texture. The compile worked, but `mapcheck structure` failed with `clip child`.

## Why

Water makes contents -3 in the clip hulls, and the structure check accepts only empty (-1) and solid (-2).

## Rule

Keep the water surface a thin func_illusionary (rendermode 2, renderamt about 170, zhlt_noclip 1) over a shallow bed players wade on; keep the bed within a 16-unit step of the landing steps so they can climb out.
