---
title: Delete build/<map>/video/chunk_*.mp4 before re-rendering a changed video; render resumes from finished chunks
area: workflow
tags: [battleaxecombatleague]
source: battleaxecombatleague walkthrough events
---

## What happened

After fixing the BattleAxe video's announcement overlay, I ran `make video` twice more and the frames didn't
change. Each run took seconds and reused the first render's chunks; only the audio was new.

## Why

`video render` skips any `chunk_NN.mp4` that already exists, so an interrupted render can pick up where it
stopped. It can't tell that the script changed.

## Rule

After changing a video script (or the map it films), `rm build/<map>/video/chunk_*.mp4` before `make video`. A
full render logs "chunk N frame ..." lines; if there are none, nothing was rendered.
