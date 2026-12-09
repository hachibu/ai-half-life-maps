---
title: Run long steps under a timeout with progress output; measure before guessing
area: workflow
source: battleaxecombatleague history; venicecanal (an agent sat 20 minutes on a foreground full build)
---

## What happened

A compile sat silent for 30 minutes; the first guess (light beams) was wrong. The real cause was lighting testing every face against every light.

Later, an agent ran `make build test views` in the foreground with a 590 s timeout and no output. The person waited
about 20 minutes and could not tell lighting from view rendering from a real hang.

## Why

Lighting cost grew with faces x lights x samples, and nothing reported progress, so a slow step looked like a hang.

## Rule

Wrap long commands in `timeout`, make them print progress, and diagnose with timings (per step, per phase) before guessing. A silent process is a bug.

An agent never runs a full build or the views in the foreground: start them in the background (`nohup ... > log &`), poll the log every 30 to 60 seconds, run build, test and views as separate steps, and kill and report any step that passes 5 minutes. Render only the views you need to look at.
