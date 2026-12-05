---
title: Show a switch's state with +0/+A texture sets; animated sets need two frames, sizes in 16s
area: textures
tags: [justincon_2026]
source: JustinCon's light switches, TVs, jukebox, Christmas lights and arcade cabinet
---

## What happened

The fun pack needed things that look different when used: TVs (a show, then black), switches (up, down), the
jukebox (dim, then bubbling lights), Christmas lights (blinking, then dark).

## Why

A func_button or func_wall switches its faces from a texture's `+0..+9` frames to its `+A..+J` frames when used
(a toggle button keeps them until used again). The `+0..` frames play at 10 a second, and so do `+A..`. The
compiler (and mapcheck) reject an animated set with only `+0`, and every texture's width and height must be
multiples of 16.

## Rule

- Name the on and off looks `+0NAME..` and `+ANAME..`, same size. A still look is two identical frames.
- A toggle func_button: spawnflags 1 (don't move) + 32 (toggle). One func_wall can carry a whole set of strips
  (all the houses' lights) and switch together from one trigger (the fuse box's `target`).
- `FitBox` fits a wall face. For a floor or a top face, set the offsets yourself (`WithOU`, `WithOV`: a top
  face's texture runs along x and down -y).
