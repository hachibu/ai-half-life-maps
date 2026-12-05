---
title: Measure the walkthrough's frame brightness; night shots and blackouts need an exposure lift
area: content
tags: [justincon_2026]
source: JustinCon's walkthrough (215 of 895 frames darker than mean luma 50 until video.AutoExpose)
---

## What happened

The walkthrough was rendered with no brightness correction, so the power blackout, the arcade, the server and back
rooms and the stormy night shots came out nearly black on a phone.

## Why

The map's lighting is moody on purpose and the preview renderer shows it as is. A video is judged on a small, often
dim screen, so a dim shot reads as a dark frame.

## Rule

- Every video program calls `video.AutoExpose` on each rendered frame (a stateless gamma lift of frames darker
  than a mean level of 92), so parallel chunks agree.
- After rendering, check brightness with ffmpeg `signalstats` (YAVG per frame): only the closing fade should be
  under 50.
