# A new feature in JustinCon

A feature is one file that registers what it needs from `init()` (`maps/justincon_2026/feature.go`): textures,
model files, a build function and views. You don't edit the texture list, `main.go`, `views.go` or the world
builder.

1. `go run ./tools/cmd/ci new feature justincon_2026 mything` writes `maps/justincon_2026/mything.go` with every
   hook stubbed (or copy `propmodel.go`, a complete one).
2. Fill in what you need. Delete the hooks you don't.
   - `build(g *gen)`: `g.w` solid brushes, `g.decor` decoration, `g.point(class, x, y, z, key, value...)` a point
     entity, `g.bent(class, brushes, key, value...)` a brush entity, `g.light(x, y, z, rgb, intensity)` a light.
   - `textures`: add by name; names must be unique in the whole WAD (the build fails with the name if not).
   - `models`: write studio models and sprites under `valve/models/<map>/`.
   - `views`: one shot aimed at each visible thing. PR CI posts no screenshots, so put a `make compare` image in the PR.
3. Keep names unique: prefix targetnames and textures with the feature's name.
4. `make quick MAP=justincon_2026`, then look at the view (`build/justincon_2026/previews/<name>.png`).
5. Add a lesson if something surprised you (`docs/lessons/README.md`), then `make readme`.

Check the leaf budget first: `make quick` prints `leafs N / 8192`. A brush prop costs about 3.5 leafs each, a round
one hundreds; a studio model costs none ([prop-model.md](prop-model.md)).
