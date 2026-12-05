---
title: Spawns and item respawn spots can't ride a func_tracktrain; build it where it starts and spawn under it
area: entities
tags: [justincon_2026]
source: JustinCon's flying jump plane
---

## What happened

The jump plane became a func_tracktrain flying an oval of path_tracks. Its cabin spawns would have been left
hanging in the air where the plane started, and the weapons' respawn spots too.

## Why

info_player_deathmatch and an item's respawn spot are fixed points. Items resting on a moving (MOVETYPE_PUSH)
brush entity ride it until taken, then respawn at their original spot. A train moves to its first path_track on
spawn, turning about its ORIGIN brush, and lighting is baked where its brushes were built.

## Rule

- Build a train's brushes (and its ORIGIN brush) at the first path_track, facing the direction it leaves in,
  and put its items and lights there too.
- Don't put spawns in a train. Use spawns in the air inside a low-gravity trigger_gravity under its path
  instead; mapcheck accepts a floating spawn only inside a trigger_gravity with gravity below 1.
- Nothing else rides a train either: GoldSrc has no parenting, so a func_tank, button or trigger stays where it
  was built. (The plane's "gunner seat" became a flak gun on the ground aiming up at it.)
- The preview renderer draws a train where it was built: aim views there. The walkthrough video can fly it
  (a dyn Transform for its model, following the path_tracks).
