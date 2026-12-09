---
title: A func_train puts the centre of its bounding box on each path_corner; put the corners at the model's centre, not its corner
area: entities
tags: [venicecanal]
source: venicecanal gondolas, found while making the canal swimmable
---

## What happened

The canal's gondolas had path corners at the minimum corner of their bounding box, with the comment that corners
"say where the box's corner goes". They were fine while the canal was a wading puddle. When the canal got a deep bed it
became clear that in the game each boat would sit about 49 units too low (and 118 too far back), with its deck under
the water.

## Why

Valve's `func_train` (trains.cpp) moves to its first corner when the game starts and places the centre of its brush
bounding box on every corner, whatever the brushes' own position (it ignores an origin brush too). Nothing in the
compiler or in `mapcheck` shows it: the map compiles and the routes pass, because entities are ignored.

## Rule

- Put each path_corner of a brush func_train at where the box's centre should be: the centre of the built brushes, and
  that plus the travel. `sail` in maps/venicecanal/zone_canal.go does this.
- The train starts on its first corner (`target`), so the video must start there too (`boat.at` in
  maps/venicecanal/video/main.go); it ping-pongs between the corners at `speed` units a second.
