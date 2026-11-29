---
title: Every interactive event needs an in-world hint at the place players get stuck
area: entities
tags: [justincon_2026, battleaxecombatleague]
source: the human couldn't find how to close BattleAxe's gates or open JustinCon's server room
---

## What happened

The human played both maps and couldn't work out how to close the cage gates in BattleAxe or open the server room
in JustinCon. Both worked, and both were in the READMEs. Nobody reads a README in the middle of a match.

## Why

A player meets the locked door or the open gate, not the switch. If nothing at that spot says what to do, the
event might as well not exist.

## Rule

- At the thing that's locked or blocked: a sign saying how to change it and where (JustinCon's "NO POWER" sign
  lists the three breakers), and a `trigger_multiple` that shows the same as a `game_text` when a player walks up.
- Make the controls look like controls: glowing, labelled, at eye height, next to what they control (BattleAxe's
  LOCK CAGE pedestals beside each gate).
- Progress messages should say where the rest is ("Flip all 3: north garage, south tunnel, west street pole").
