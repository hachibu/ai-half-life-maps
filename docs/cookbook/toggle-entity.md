# Something a player switches on and off, or breaks

| Want | Use | Example |
|---|---|---|
| a model/sprite that turns off when shot | `func_breakable` with `target` = the `env_sprite`'s targetname | `snowmodel.go`, `propmodel.go` |
| everything with one name switches together | give them the same `targetname`; one trigger fires all (sprites, lights) | the fuse box and `xlights` in `fun.go` |
| a button that toggles a texture | `func_button` + a `+0`/`+A` texture set | light switches, TVs in `fun.go` |
| a toggled light | a `light` with a `targetname` | `houseFun` in `fun.go` |
| a teleport that only works sometimes | `trigger_teleport` with `master`, a multisource gated by a relay | the plane boarding pad in `plane.go` |
| a spawn weapon set | an unnamed `game_player_equip` (a named one removes the defaults) | `fun.go` |

Rules that bite: [toggle textures](../lessons/2026-12-05-toggle-textures.md) (animated sets need two frames, sizes
in 16s), [multisource](../lessons/2026-12-05-multisource-needs-a-targeting-source.md),
[emit lists late](../lessons/2026-12-05-emit-lists-after-everything-fills-them.md).

`make quick` runs the wiring check: every `target` must name an existing `targetname`.
