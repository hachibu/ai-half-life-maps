---
title: Iterate with make quick (about a minute); run the full build once, before pushing
area: workflow
tags: []
source: JustinCon sessions (full build and views took 7+ minutes per try; the draft build is 40 s with the same limits)
---

## What happened

Every try at a change ran `make build test views`: about 3 minutes of lighting, a few more for views, then lint.
Mistakes (a texture registered twice, a light with a Go format leak, a missing model file, gofumpt) showed up
late, or silently never. A cheaper model spent most of its turns waiting and polling.

## Why

Only the final look needs full lighting. `make build LIGHT=quick VIS=fast` produces the same BSP structure, so the
limits (leafs, clipnodes, light samples) and all the checks are the same.

## Rule

- Iterate with `make quick MAP=<map>`: gofmt, vet, unit tests, the draft build and every check in about a minute.
  Use `make lint-changed` for lint.
- Before pushing, once: `make lint`, then `make build test views MAP=<map>`, and look at the images.
- A silent failure is a missing check: when a mistake got through, add the check to `mapcheck assets` or the
  generator, with a message that says what to change.
