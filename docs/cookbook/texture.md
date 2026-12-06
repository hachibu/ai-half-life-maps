# A texture

- **Register** it in your feature's `textures` hook (`add("MYFEATURE_FLOOR", draw)`) or, for a shared one, the
  list in `textures.go`. A name registered twice fails the build and names the duplicate.
- **Size:** a multiple of 16. Animated sets (`+0NAME`, `+1NAME`) need at least two frames; `+A..` is the switched
  state ([lesson](../lessons/2026-12-05-toggle-textures.md)).
- **Scale:** how many world units a texel covers is set per name in the `scale` map in `main.go`; the default suits
  64-pixel textures.
- **Glow:** add the name to `emissive()` in `textures.go` (`Glow` 0 to 255) to make it light the room.
- **Footsteps** come from the texture's name matching Half-Life's `materials.txt`
  ([lesson](../lessons/2026-12-05-footsteps-from-materials-txt.md)): name a wood floor `WOODFLOOR`, a metal
  grate `GRATE1`, and so on.
- **Photos:** only CC0 or equivalent, listed in `tools/mapkit/photos/README.md`. A trial found photo textures help
  wood and plaster but clash with the flat, bright shop art, so they were not merged.

`mapcheck assets` (part of `make test`) reports textures no face uses.
