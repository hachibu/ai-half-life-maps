---
title: Budget friction triggers and verify every way off a slippery surface
area: geometry
tags: [justincon_2026]
source: three PRs (#155, #157, #158) that each passed pr-compile-maps and together put main at 8198 of 8192 leafs
---

## What happened

Three PRs each passed `pr-compile-maps`, then merged one after another and `main` failed with 8198 of 8192 leafs. The
friction fix alone added 11 separate `func_friction` entities (about 6 leafs each); the server-room button added 12 more.

## Why

Each PR was tested against the `main` it branched from, not against the other two. Separately, one entity per
trigger box splits the world more than one entity holding the same boxes.

## Rule

Count the extra leaves after compiling. Combining brushes with the same keyvalues can help when they form
one continuous zone. Keep the reset volumes around a rink individually bounded so their combined bounding box
cannot cover the ice. Stock multiplayer movement can carry the previous friction setting onto dry ground.
Check both ends, both sides, corners, and jumps over the boards with standing and crouched player hulls.
Keep the branch up to date so the compile check sees the combined geometry.
