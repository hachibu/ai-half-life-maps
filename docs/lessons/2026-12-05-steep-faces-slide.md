---
title: Faces steeper than about 45 degrees make players slide; use them for slides and sled runs
area: geometry
tags: [justincon_2026]
source: JustinCon's sled hill
---

## What happened

The sled hill needed players to slide down fast, which flat ground with low friction doesn't do: the player's
own movement controls speed there.

## Why

GoldSrc treats a surface whose normal's z is under 0.7 (steeper than about 45 degrees) as not ground: the
player falls along it, gaining speed, the way surf maps work. func_friction then keeps the speed on the flat at
the bottom.

## Rule

For a slide, make the face 50-60 degrees (the sled hill drops 256 over 180), give it a run-out with
func_friction (5-15%), and a kicker (about 30 degrees) to launch. Keep it out of walking routes: mapcheck's
routes fail if a start is boxed in.
