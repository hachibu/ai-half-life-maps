---
title: A named game_player_equip still switches off the default spawn weapons; add an unnamed one for spawns
area: entities
tags: [justincon_2026]
source: JustinCon's "pistol on spawn" (the armory's named equip had silently removed it)
---

## What happened

JustinCon players spawned with only a crowbar. The map's one game_player_equip was the server room's ARMORY
(named, fired by a button), but its presence alone stopped the game handing out the default crowbar and pistol.

## Why

The multiplayer rules give the default loadout only when the map has no game_player_equip at all, named or not.
An unnamed game_player_equip is the one applied at every spawn.

## Rule

Any map with a game_player_equip also needs an unnamed one with the spawn loadout (e.g. `weapon_crowbar`,
`weapon_9mmhandgun`, `ammo_9mmclip`).
