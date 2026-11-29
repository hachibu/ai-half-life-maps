---
title: Key cached compiles on the generated files, not the source, and leave packaging output out of the key
area: ci
tags: []
source: caching compiled maps and videos in CI
---

## What happened

Lighting is about 150 s of a 200 s map build, and the release rendered both walkthrough videos (about 3.5 min each)
on every merge, even for maps the merge didn't touch. CI now caches compiled maps and videos. The first fingerprint
differed between a fresh checkout and a built tree.

## Why

`ci package` copies the .bsp and writes the .res into `build/<map>/valve/maps/`, so a fingerprint over `valve/`
changes once a map has been packaged.

## Rule

- `make buildkey` hashes what the generator writes (.map, .wad, `valve/` minus `valve/maps/`), the SDHLT commit and
  the Makefile. A refactor that generates the same files keeps the key and skips lighting.
- Cache only the compiler's output (.bsp, logs). Re-run `ci package` on a hit: the zip carries the map's README,
  which isn't in the key.
- If a new step writes into the generated tree, keep it out of the key, and check the key from a fresh worktree
  matches the key after a full build.
- The video key is the map's own code (not its README), `tools/` and the Makefile: anything that can move a camera
  or change a frame.
