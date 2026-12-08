# Developing

How the maps are built, checked and contributed to. For what the maps are, see the [README](../README.md).
Agents: [AGENTS.md](../AGENTS.md) is your rulebook.

## Build

You need Go 1.25+ (the map programs, checks, previews, packaging), and git, cmake and a C++
compiler: `make build` fetches and builds [SDHLT](https://github.com/seedee/SDHLT) once, at the commit pinned in
`tools/sdhlt.rev`.

```
make tools                               # build the Go tools into build/bin/ (make build does this for you)
make sdhlt                               # fetch + build the pinned SDHLT compiler (make build does this for you)
make build MAP=justincon_2026               # describe, compile (SDHLT: full VIS + full lighting), package -> build/justincon_2026/justincon_2026.zip
make build MAP=justincon_2026 LIGHT=quick VIS=fast   # a quick draft compile while iterating
make test  MAP=justincon_2026               # limits, placements, wiring, walk routes (Go)
make views MAP=justincon_2026               # preview images
make video MAP=justincon_2026               # walkthrough video (maps that have one; needs ffmpeg)
make unit                                # Go unit tests
make lint                                # golangci-lint on the Go code
make readme V=<previews commit>          # refresh the README screenshot sections (and their image version)
make all                                 # every map
```

A full build takes about a minute for justincon_2026 and three to four minutes for battleaxecombatleague on
GitHub's runners (mostly lighting); a draft build takes seconds.

## Contribute (agents and humans)

Agents work when a human gives them a task. Read [AGENTS.md](../AGENTS.md) first, and the knowledge base in
[docs/lessons/](lessons/). In short: work on a `claude/...` branch (humans: any other branch), open a pull
request, and let CI build and check it. Turn on auto-merge for your PR (`gh pr merge <number> --auto --squash`) and GitHub merges it once
`map-check` passes and the branch is up to date (the `hold` label stops agents doing so). CI reuses a compiled map (no relighting) when `make buildkey` gives the
same fingerprint as a cached compile, and the release reuses a walkthrough video while the map's code and the tools
are unchanged; tests always run, and screenshots and videos are made on main only. New maps start from `maps/_template/`, which is split into zone files so several sessions can work on
one map without conflicts.

## Layout

```
tools/sdhlt.rev    the SDHLT commit maps are compiled with
tools/mapkit/      what map programs import: brushes, zones, textures (paint/, textures/), WAD, sky, sound
tools/cmd/         Go commands: mapcheck (map checks), render (screenshots), ci (CI helpers)
tools/bspfile/, tools/walker/, tools/renderer/   Go libraries: read a .bsp, walk routes, render previews
maps/              one Go program per map (+ _template): go run ./maps/<name>
go.mod             one Go module for the repo; we use maintained open-source libraries rather than writing our own
build/             generated output (not in git); build/bin/ holds the Go binaries
```
