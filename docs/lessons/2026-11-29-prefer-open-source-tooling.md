---
title: Use maintained open-source libraries and tools instead of writing our own; ask the human to add the Go module
area: go
tags: []
source: the human's direction after we hand-ported OpenSimplex2 noise instead of adding a library
---

## What happened

We needed better noise and wrote it ourselves twice: first value noise, then a hand port of OpenSimplex2 (#113, on
hold), because the repo had a "no dependencies" rule and agent sessions can't reach the Go module proxy. The
human's direction: lean towards open-source tooling instead of writing it.

## Why

A library many projects use is battle-tested, someone else maintains it, and we get its fixes and improvements by
bumping a version. Our own copy is code we have to test, debug and keep up to date, and it falls behind upstream.

## Rule

- Before writing an algorithm or a file-format reader/writer, look for a maintained open-source Go package
  (pkg.go.dev, the upstream project's own Go port) with a permissive licence (MIT, BSD, Apache-2.0, CC0,
  Unlicense). Prefer the upstream author's port (e.g. FastNoiseLite's `Go/` for OpenSimplex2 noise).
- Use it through a small wrapper in `tools/mapkit` so a map program never imports it directly and it can be swapped.
- Agent sessions can't reach proxy.golang.org, and switching off checksum checks (`GOSUMDB=off`, `GOPROXY=direct`)
  is not allowed. Ask the human to run `go get <module>@<version>` and push `go.mod`/`go.sum`, then build on that.
  Don't hand-port a library to get around the block.
- Write our own only when nothing suitable exists, or the job is a few lines; say why in the PR.
