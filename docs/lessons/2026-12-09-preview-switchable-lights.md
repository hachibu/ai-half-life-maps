---
title: Check all baked light styles before brightening a room that looks dark in a preview
area: lighting
tags: [justincon_2026]
source: JustinCon blue-house preview review
---

## What happened

The blue-house computer room looked black in the gallery despite having three lights on its basement switch.

## Why

A BSP face can have four RGB lightmaps. The preview read only the first, which held little light in that room. The other layers carried the switchable lights.

## Rule

Render the same camera with the lights in their map-start state and compare it with the original before adjusting the map. Include each active layer in the sum and advance past the full RGB plane for each inactive layer.
