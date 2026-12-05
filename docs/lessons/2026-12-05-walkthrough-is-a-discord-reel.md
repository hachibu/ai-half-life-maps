---
title: The walkthrough video is a 30-second, Discord-size reel of the coolest moments, cut from a full film
area: workflow
tags: []
source: user request (post the videos on Discord); tools/video/reel.go
---

## What happened

The walkthroughs were 51 s and 145 s (10 MB and 28 MB), too big to post on Discord, and new features weren't in
them.

## Why

Discord's upload limit without Nitro is 10 MB. A long tour at a watchable bit rate can't fit; a highlights cut
can.

## Rule

- Each map's video program renders a full-length film (video/full.mp4), and `reel` cuts the walkthrough from it:
  clips at up to 2x (the pitch is kept), at most 31 s, under 9.5 MB (checked).
- When a map gets something new, give the film a shot of it and put the coolest moments in the reel.
- Animate what moves in the game (doors, fans, a train along its track) with dyn transforms, and keep the
  camera out of solids (`video check`).
