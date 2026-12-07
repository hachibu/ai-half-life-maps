---
title: Check the footprints of neighbouring buildings before adding one, and look at the seam in a view
area: geometry
tags: [justincon_2026]
source: Old Ember Bar-B-Q (#178), whose west wall cut through Rewind Video's back room until #181
---

## What happened

The barbecue hall went in next to Rewind Video. Its west wall (x -1840) ran through Rewind's back room (x -1872 to
-1752), and the walkthrough video's back-room shot flew through the wall. Every check passed: structure, routes,
views and the camera check only see what a route or a camera touches, and overlapping brushes still compile.

## Why

No check compares one building's footprint with another's. Each building is a set of absolute coordinates in its own
file, so a new one never sees what is already standing where it goes.

## Rule

- Before placing a building, list the other footprints in that area (`grep` the x and y constants of the neighbours)
  and keep at least a wall's thickness between them.
- Add a view across the seam between two buildings and look at it; a shot through a wall is the usual sign.
- When two collide, move the smaller, newer or less central one, and move its view, route and video keys with it.
