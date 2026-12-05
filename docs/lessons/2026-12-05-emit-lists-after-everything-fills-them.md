---
title: Turn a shared brush list into entities only after everything that adds to it has run
area: entities
tags: [justincon_2026]
source: JustinCon's shop windows, never in the map (found adding window alarms)
---

## What happened

Elite Comics, Rewind Video and Taco Tower were built with glass in their windows, but the windows were open holes
in the game.

## Why

The shops appended their panes to `g.glass`, but `generate` turned `g.glass` into func_breakables right after
the houses, before the shops were built: everything added later was dropped.

## Rule

Emit a list a builder appends to (glass, decoration, an entity's brushes) once, after every builder has run (in
`write`), or give later builders their own list and emit it after them. Check a new feature's brushes reach the
map (a view of it), not just that the code ran.
