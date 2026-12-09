---
title: The walkthrough video is a 30 to 40 second, Discord-size reel of the coolest moments, cut from a full film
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
  clips at a calm 1x to 1.5x so pans can be followed and text read (the pitch is kept; fewer, longer clips rather than fast ones; merge back-to-back clips, each cut flashes white), a whole 30 to 40 s (the clip list must add up to it, checked; `reel` pads or
  cuts the last frame to the whole second), under 9.5 MB (checked).
- Cut it with `-map_chapters -1 -dn`: the film's chapter track is as long as the film, and players showed a
  30-second reel as 2:47 long with black after the first 30 s. After cutting, `ffprobe` must show only a video
  and an audio stream, both the same whole 30 to 40 s.
- When a map gets something new, give the film a shot of it and put the coolest moments in the reel.
- Animate what moves in the game (doors, fans, a train along its track) with dyn transforms, and keep the
  camera out of solids (`video check`).
