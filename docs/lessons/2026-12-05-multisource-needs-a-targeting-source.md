---
title: A multisource only counts entities that target it; gate a teleport or trigger through a relay
area: entities
tags: [justincon_2026]
source: JustinCon's plane boarding pad and secret arcade cabinet
---

## What happened

The boarding pad's teleport works only while the flying plane is over its destination, and the arcade's only for
a moment after the third use. Both use a multisource as the trigger_teleport's `master`, toggled by a
path_track's `message` and by a game_counter.

## Why

A multisource registers its sources once, at spawn: the entities whose `target` is its name (multi_managers
included). A Use from anything else (a path_track's message, a counter firing by name) is ignored, and with no
sources at all it counts as always on. Every Use toggles its source's state, whatever the use type.

## Rule

- Put a trigger_relay (or a multi_manager) between whatever fires and the multisource, with `target` set to the
  multisource's name.
- Pair the toggles (on, then off) and make sure the first one a round sees is the "on": the boarding pad's
  destination is at the top of the loop so the plane, starting at the bottom, opens it first.
- A multi_manager can fire the same target twice with `name#1` keys (on at 0 s, off at 1.5 s).
