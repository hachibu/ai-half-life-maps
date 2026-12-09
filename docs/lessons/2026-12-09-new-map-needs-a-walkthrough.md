---
title: A new map ships with its walkthrough: add maps/<map>/video/ in the same PR as the map
area: workflow
tags: [venicecanal]
source: Add Venice Canal map (#203), which merged with no walkthrough; the user asked for one afterwards
---

## What happened

PR #203 added the Venice Canal map with its zones, views, routes and README, but no `maps/venicecanal/video/`. The
release then had no walkthrough reel for it, and the human had to ask for one in a follow-up.

## Why

Nothing fails when a map has no video: the release workflow only builds one when `maps/<map>/video/` exists
(`hashFiles(...) != ''`), and the template and checklist for a new map never mention it. The walkthrough is one of the
things players get with every map, so a missing one is easy to miss and only a human notices.

## Rule

- A pull request that adds a map also adds its walkthrough: `maps/<map>/video/main.go` (a camera path, captions, a
  soundtrack, a 30 to 40 s `reel`; see `docs/cookbook/video.md`), checked with `make video MAP=<map>` and
  `make video-check MAP=<map>` before pushing.
- Say in the PR description that the walkthrough is included (or why it is not).
- Adding a map to a repo that already has maps is a moment to look at what the other maps ship with, not only at
  what the task named: compare the new map's folder with an existing map's.
