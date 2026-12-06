# A prop as a studio model

Use a model for anything round, detailed or repeated outdoors: the map is near its leaf limit and a model costs
no leafs ([lesson](../lessons/2026-12-05-props-as-studio-models.md)).

Copy `maps/justincon_2026/propmodel.go` (cans, lamps, a stop sign) or `snowmodel.go` (breakable) or
`xlightmodel.go` (animated, glowing).

- **Mesh:** build it from `smMesh` helpers (`prism`, `ball2`, `stick`, `slab`, `cone`) in model space, feet at the
  origin, facing -y; `newProp("s"|"n"|"e"|"w")` turns it. Give every triangle one palette index: the game
  interpolates the index across a triangle, so mixed indices smear colours.
- **Texture:** a 64x16 palette where the texel at x is palette entry x. Shading is baked (the normals all point
  up). `Flags: mapkit.MDLFullbright` makes it glow in the dark (lamp glass, bulbs).
- **Entity:** `env_sprite` with `model`, `spawnflags 1` (on), `rendermode 0`, `framerate 1`, at the feet.
- **Collision:** models aren't solid. Put an invisible brush entity round it: `func_wall` (poles) or
  `func_breakable` with `target` = the sprite's targetname (shoot it and the model switches off), both with
  `rendermode 2`, `renderamt 0`.
- **Animation:** bones only translate. One bone per thing that changes; park what is "off" at z = -20000 in that
  frame (`xlightmodel.go`). `FPS` and `Frames` set the loop.
- **Write it** from your feature's `models` hook; `make quick` fails if a `models/<map>/...` path an entity uses
  was never written.
