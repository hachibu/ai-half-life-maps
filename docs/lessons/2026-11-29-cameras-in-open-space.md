---
title: Place every preview camera in open space; `make test` fails a view whose camera is inside solid
area: ci
source: BattleAxe's `stairs` preview showed a large black area for weeks
---

## What happened

BattleAxe's `stairs` view had a hand-typed camera 262 units inside the stadium wall. The renderer culls the backs of
faces, so everything between the camera and the open air drew as nothing: a large black area. CI's blank-image
check only fails a frame that is one flat colour, so it passed.

## Why

Views are typed by hand and the stadium was reshaped after the view was written; nothing checked the camera again.

## Rule

- `make test` runs `mapcheck views`: every view's camera (and points 2 units around it) must be open space. Fix
  the view, never the check.
- Prefer cameras computed from the map's own geometry (BattleAxe's `stairsView` uses `onoct`), so they move with it.
