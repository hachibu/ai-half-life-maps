---
title: Separate Use targets even on opposite sides of a thin wall and test the actual Use key
area: entities
tags: [justincon_ue]
source: JustinCon Ultimate Edition kitchen bypass trials
---

## What happened

A walk to the blue kitchen panel passed, and directly firing its button restored the grid.
A client standing in front of it pressed Use and changed the TV on the other side of the partition.

## Why

The Half-Life SDK checks nearby objects that advertise Use and scores their alignment with the player's
view. Two controls a partition apart can both qualify. A route test only checks where the player can
stand. A direct call skips selection entirely.

## Rule

Stagger controls along a shared wall. Check each from the aisle with normal eye height, real view angles
and the Use input. Inspect both the intended target and its neighbours after the press.
