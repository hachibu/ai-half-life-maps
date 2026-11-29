---
title: Make anything that flows one way (rain sheets, a waterfall, a river) a scroll texture on a func_conveyor, not a looping +0 animation
area: textures
source: Prairie Loop's snow didn't move (the human noticed)
---

## What happened

Prairie Loop's snowfall was a grid of sheets with a 10-frame animated texture (`+0SNOWFALL` .. `+9SNOWFALL`). In
the game every flake dropped 40 units over its one-second life and snapped back, so the storm twinkled in place
instead of falling. The preview renderer didn't animate textures at all, so screenshots and the walkthrough video
showed it frozen, and nothing flagged it.

## Why

An animated texture cycles 10 frames a second and then repeats, so whatever moves in it must return to where it
started within one second. At snow speeds that is a few dozen units: motion too small to read from a distance.

## Rule

For a surface that should keep moving one way (a waterfall, a river, a sheet of rain), use a texture whose name
starts with `scroll` on a `func_conveyor`. (Snow is now 3-D flakes instead: see the snowfall lesson.)

- Point the motion with the face's u axis, using `Tex.WithAxes`: the engine slides a scroll texture towards +u.
  Set it only on the faces you see. On a face whose normal lies along u, the texture is undefined and compilers
  reject it.
- The conveyor's `speed` is texels a second (100 if unset). Multiply it by the texture scale to get units a
  second.
- `spawnflags 3` (no push, not solid) and `zhlt_noclip 1` keep it purely visual and out of the clipnode budget.
- The renderer animates `+N` textures and scrolls conveyor scroll textures. To check motion, render the same view
  at two times; screenshots alone won't show it.

The direction is confirmed in the game: with u = (0, 0, -1) and a positive speed, Prairie Loop's snow falls.
