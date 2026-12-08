---
title: Render only the frames the walkthrough reel uses; a shot added to the film must not make every release slower
area: ci
tags: [justincon_2026]
source: the video after the band room, arcade and tunnel shots, when releases kept taking longer
---

## What happened

Every shot added to JustinCon's full-length film made the release's video step longer. The film had grown to about 224 s
(6700 frames), but the published walkthrough is a 40 s reel cut from it, and its clips use only about a third of the film.
`make video` rendered every frame of the film (two workers, 220-frame chunks) so the reel could trim a few seconds from it.
The reel is rebuilt whenever the map's code changes, so the cost was paid on most merges.

## Why

The film and the reel are separate things with separate sizes. The reel is capped at 40 s for Discord, while the film grows
with every shot, so a rendering step sized by the film's length gets slower with each addition even though the output stays
the same size.

## Rule

- Render only what ships: frames outside the reel's clips are black placeholders (`inReel` in `maps/<map>/video/main.go`),
  and a chunk with no clip frames is a black chunk without loading the map, so the timeline and the cut stay the same.
- When you add a shot to the film, add it to the reel only by swapping out a clip (the reel stays whole seconds, 30 to 40);
  a new shot that is not in the reel costs almost nothing to render.
- When a step gets slower with every change, ask what the step produces and how big that is, not how much input it reads.
- Check the cost after a video change: count the frames rendered against the film's frames before you push.
