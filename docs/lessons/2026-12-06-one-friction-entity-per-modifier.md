---
title: Put every func_friction (or other trigger) zone of one kind in a single entity; each separate entity costs leafs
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

Give all zones with the same keyvalues one `func_friction` entity with several brushes (this freed 29 leafs), and
keep the repo's "branches must be up to date" rule on so `pr-compile-maps` runs on the merged result.
