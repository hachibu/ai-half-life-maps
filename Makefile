# Half-Life 1 map pipeline.  Every map lives in maps/<name>/ and builds into build/<name>/.
#   make build MAP=justincon_2026     generate (go run ./maps/<name>) + compile (SDHLT: full VIS + full lighting) + package -> build/justincon_2026/justincon_2026.zip
#   make build MAP=x LIGHT=quick VIS=fast   a much faster draft compile while iterating locally
#   make lint                      golangci-lint: gofumpt, go vet, staticcheck, errcheck, unused (tools/.golangci.yml)
#   make test  MAP=justincon_2026     structure/limits, placements, wiring, walk routes, preview cameras
#   make unit                      Go unit tests (go test): the helpers that must match the old generator's output
#   make views MAP=justincon_2026     preview images  -> build/justincon_2026/previews/
#   make play  MAP=justincon_2026     gameplay report (spawns, weapons, sightlines, dead ends, where players run) and a
#                                  top-down plan -> build/justincon_2026/play.txt and plan.png; fails on its hard rules
#   make video MAP=justincon_2026     the walkthrough: 30 to 40 s of highlights, Discord size (maps with video/main.go)
#   make quick MAP=x               the fast loop (about a minute): vet, gofmt, unit tests, a draft build (fast VIS and lighting,
#                                  same limits as the real one) and every check. Run it after each change; CI does the full build.
#   make setup                     check the toolchain (go, ffmpeg, cmake, golangci-lint), build the tools and SDHLT
#   make sync                      fetch and rebase the current branch on origin/main (a stale local main is a trap)
#   make lessons FOR="maps/x/a.go"     only the lessons that apply to the files you will change
#   make lint-changed              lint only what differs from origin/main (seconds, not minutes)
#   make baseline MAP=x            save the current previews as the "before" (run before you edit)
#   make compare MAP=x [VIEWS="a b"]   one before/after sheet -> build/compare_x.png (default: the 6 most changed views)
#   make video-check MAP=x         the walkthrough is a whole 30 to 40 s, one video + one audio stream, Discord size, not dark
#   make all                       build + test every map
#   make buildkey MAP=x            a fingerprint of what `make build` compiles (CI reuses a compiled map when it matches)
#   make readme                    regenerate the README maps table and the lessons index in AGENTS.md
# Long steps run under `timeout` and print progress; a silent process is a bug.

MAP     ?=
MAPS    := $(filter-out _template,$(notdir $(wildcard maps/*)))
BD       = build/$(MAP)
TIMEOUT ?= 1800

.PHONY: setup sync lessons tools sdhlt lint lint-changed unit quick baseline compare build buildkey test play views video video-check all check-map readme

check-map:
	@test -n "$(MAP)" || (echo "usage: make <target> MAP=<one of: $(MAPS)>"; exit 2)
	@test -d maps/$(MAP) || (echo "no such map: maps/$(MAP)"; exit 2)

# SDHLT (https://github.com/seedee/SDHLT): the GoldSrc compiler suite, built from the commit in tools/sdhlt.rev.
# It is GPLv2 + Valve's SDK EULA, so it is fetched and built here, never committed. Needs git, cmake and a C++ compiler.
SDHLT_REV := $(shell cat tools/sdhlt.rev)
SDHLT     = $(CURDIR)/build/sdhlt/$(SDHLT_REV)/tools
# Releases (main) build what players get: full VIS and full lighting. PR CI passes VIS=fast. LIGHT=quick VIS=fast is a draft mode for
# local iteration. Full VIS stays fast because the maps put small brushes in func_detail (tools/mapkit).
LIGHT    ?= full
VIS      ?= full
BSPFLAGS  = -maxnodesize 2048
ifeq ($(VIS),full)
VISFLAGS  =
else
VISFLAGS  = -fast
endif
ifeq ($(LIGHT),full)
RADFLAGS  =
else
RADFLAGS  = -fast -bounce 2
endif

$(SDHLT)/sdHLRAD: tools/sdhlt.rev
	rm -rf build/sdhlt/$(SDHLT_REV) && mkdir -p build/sdhlt
	git clone -q https://github.com/seedee/SDHLT build/sdhlt/$(SDHLT_REV)
	cd build/sdhlt/$(SDHLT_REV) && git -c advice.detachedHead=false checkout -q $(SDHLT_REV) \
	  && cmake -S . -B b -DCMAKE_BUILD_TYPE=Release > /dev/null && cmake --build b -j > /dev/null
	@test -x $(SDHLT)/sdHLRAD && touch $(SDHLT)/sdHLRAD

sdhlt: $(SDHLT)/sdHLRAD

# compile MAP_DIR NAME: the four SDHLT steps on NAME.map (+ NAME.wad) in MAP_DIR, writing NAME.bsp there.
# -nowadtextures embeds every texture in the .bsp, so the map needs no separate .wad.
define compile
	cd $(1) && timeout $(TIMEOUT) $(SDHLT)/sdHLCSG -nowadtextures $(2) > $(2).csg.log \
	  && timeout $(TIMEOUT) $(SDHLT)/sdHLBSP $(BSPFLAGS) $(2) > $(2).bsp.log \
	  && timeout $(TIMEOUT) $(SDHLT)/sdHLVIS $(VISFLAGS) $(2) > $(2).vis.log \
	  && timeout $(TIMEOUT) $(SDHLT)/sdHLRAD $(RADFLAGS) $(2) > $(2).rad.log \
	  || (tail -40 $(2).log; exit 1)
	@cd $(1) && for t in csg bsp vis rad; do printf '  %-4s %s\n' $$t "$$(grep -h 'seconds elapsed' $(2).$$t.log | tail -1)"; done
endef

# The Go commands (tools/cmd/*) -> build/bin/, built together whenever any Go source changes.
BIN      = build/bin
MAPCHECK = $(BIN)/mapcheck
RENDER   = $(BIN)/render
CI       = $(BIN)/ci
GO_SRC  := $(shell find tools -name '*.go') go.mod

$(MAPCHECK) $(RENDER) $(CI) &: $(GO_SRC)
	@mkdir -p $(BIN)
	go build -o $(BIN)/ ./tools/cmd/...

tools: $(MAPCHECK) $(RENDER) $(CI)

build: check-map $(SDHLT)/sdHLRAD $(CI)
	timeout $(TIMEOUT) go run ./maps/$(MAP)
	@echo "compiling $(MAP) with SDHLT ($(LIGHT) lighting, $(VIS) vis)"
	$(call compile,$(BD),$(MAP))
	$(CI) package $(MAP)

# buildkey: a fingerprint of everything `make build` turns into the .bsp: the generated map, textures and assets
# (so a refactor that generates the same files keeps the key), the compiler version and this Makefile (compile
# flags); valve/maps/ is left out because packaging writes the .bsp and .res there. CI keys its cache of compiled maps on it (lighting is most of a build).
buildkey: check-map
	@timeout $(TIMEOUT) go run ./maps/$(MAP) > /dev/null
	@{ find $(BD)/$(MAP).map $(BD)/$(MAP).wad $(BD)/valve -type f ! -path "$(BD)/valve/maps/*" 2>/dev/null | LC_ALL=C sort | xargs sha256sum; \
	  sha256sum Makefile tools/sdhlt.rev; } | sha256sum | cut -c1-20

test: check-map $(MAPCHECK)
	$(MAPCHECK) structure $(BD)/$(MAP).bsp
	$(MAPCHECK) placements $(BD)/$(MAP).bsp
	$(MAPCHECK) wiring $(BD)/$(MAP).bsp
	$(MAPCHECK) assets $(BD)/$(MAP).bsp $(BD)/valve
	@mkdir -p $(BD) && go run ./maps/$(MAP) routes > $(BD)/routes.json
	timeout 900 $(MAPCHECK) routes $(BD)/$(MAP).bsp $(BD)/routes.json
	@go run ./maps/$(MAP) views > $(BD)/views.json
	$(MAPCHECK) views $(BD)/$(MAP).bsp $(BD)/views.json

# play: how the map plays, measured on a walk grid flooded from the spawns (tools/play). Its "look at" list is for
# a designer to weigh; its hard rules (every spawn and pickup reachable, no pit without a way out, spawn pairs in
# sight within map.toml's play_spawn_pairs_in_sight) fail it. Needs a compiled map (make build or make quick).
play: check-map $(MAPCHECK)
	@test -f $(BD)/$(MAP).bsp || (echo "no $(BD)/$(MAP).bsp: run make quick MAP=$(MAP) first"; exit 2)
	timeout 600 $(MAPCHECK) play $(BD)/$(MAP).bsp $(BD)/plan.png > $(BD)/play.txt; s=$$?; cat $(BD)/play.txt; exit $$s

views: check-map $(RENDER)
	@mkdir -p $(BD) && go run ./maps/$(MAP) views > $(BD)/views.json
	timeout 900 $(RENDER) views $(BD)/$(MAP).bsp $(BD)/valve $(BD)/views.json $(BD)/previews

video: check-map $(CI)
	@test -f maps/$(MAP)/video/main.go || (echo "$(MAP) has no video/main.go"; exit 2)
	timeout 900  go run ./maps/$(MAP)/video check
	timeout 3600 go run ./maps/$(MAP)/video render
	timeout 900  go run ./maps/$(MAP)/video audio
	cd $(BD)/video && ls chunk_??.mp4 | sort | sed "s/^/file '/; s/$$/'/" > list.txt \
	  && ffmpeg -y -loglevel error -f concat -safe 0 -i list.txt -c copy video_only.mp4 \
	  && ffmpeg -y -loglevel error -i video_only.mp4 -i audio.wav -map 0:v -map 1:a -map_chapters -1 -dn -c:v copy -c:a aac -b:a 160k -shortest full.mp4
	timeout 600  go run ./maps/$(MAP)/video reel
	@ls -la $(BD)/$(MAP)_demo.mp4
	$(CI) videocheck $(BD)/$(MAP)_demo.mp4

video-check: check-map $(CI)
	$(CI) videocheck $(BD)/$(MAP)_demo.mp4

# The fast loop. `make build LIGHT=quick VIS=fast` is ~35 s for JustinCon (full lighting alone is ~3 minutes) and
# reports the same limits, so everything but the final look is checked here.
quick: check-map
	@test -z "$$(gofmt -l tools maps)" || (echo "gofmt needed (golangci-lint fmt fixes it, gofumpt style):"; gofmt -l tools maps; exit 1)
	go vet $(GO_PKGS)
	go test $(GO_PKGS)
	$(MAKE) build MAP=$(MAP) LIGHT=quick VIS=fast
	$(MAKE) test MAP=$(MAP)
	$(MAKE) play MAP=$(MAP)
	@echo "quick checks passed for $(MAP). Before pushing: make lint, then make build test views MAP=$(MAP) (full lighting), and look at the views."

baseline: check-map
	@test -d $(BD)/previews || (echo "no previews yet: run make views MAP=$(MAP) first"; exit 2)
	rm -rf $(BD)/previews_base && cp -r $(BD)/previews $(BD)/previews_base

compare: check-map $(CI)
	@test -d $(BD)/previews_base || (echo "no baseline: run make baseline MAP=$(MAP) before editing, then make views after"; exit 2)
	$(CI) compare $(BD)/previews_base $(BD)/previews build/compare_$(MAP).png $(VIEWS)

all:
	@set -e; for m in $(MAPS); do $(MAKE) build MAP=$$m && $(MAKE) test MAP=$$m; done

readme: $(CI)
	$(CI) readme
	$(CI) lessons
	$(CI) codemap

lessons: $(CI)
	@test -n "$(FOR)" || (echo 'usage: make lessons FOR="maps/justincon_2026/fun.go tools/video/reel.go"'; exit 2)
	@$(CI) lessons --for $(FOR)

# setup: what a fresh session needs. Go must match go.mod (sandboxes often keep a newer one under /usr/local/go*/bin).
setup:
	@need=$$(sed -n 's/^go //p' go.mod); have=$$(go env GOVERSION 2>/dev/null | sed 's/^go//'); 	  case "$$have" in "$$need"*|"") ;; esac; 	  if [ -z "$$have" ]; then echo "MISSING go (need $$need); look in /usr/local/go*/bin: $$(ls -d /usr/local/go*/bin 2>/dev/null | tr '\n' ' ')"; exit 1; \
	  else echo "go $$have (go.mod wants $$need)"; fi
	@for t in ffmpeg ffprobe cmake golangci-lint gh; do if command -v $$t >/dev/null; then echo "ok      $$t"; else echo "MISSING $$t"; fi; done
	@git config pull.ff only && echo "git: pull.ff only (a divergent pull now fails instead of asking)"
	$(MAKE) tools sdhlt
	@echo "setup done. Next: make quick MAP=<map>"

sync:
	git fetch -q origin
	git rebase origin/main
	@echo "rebased on origin/main ($$(git rev-parse --short origin/main))"

# Go unit tests: seconds, no map build needed. mapkit's number and vector helpers are checked against values
# taken from Python and numpy, the reference the generated .map text has to keep matching.
unit:
	go test $(GO_PKGS)

# golangci-lint (config: tools/.golangci.yml) covers gofumpt (a stricter gofmt), go vet, staticcheck, errcheck, unused and ineffassign.
# Go's ./... skips directories starting with _, so the template map is listed on its own.
GO_PKGS = ./... ./maps/_template
# Install v2.15.0, the version CI pins: https://golangci-lint.run/docs/welcome/install/local/
# lint-changed lints only what differs from origin/main: the same rules in seconds instead of minutes.
lint-changed:
	@if command -v golangci-lint >/dev/null; then timeout 600 golangci-lint run -c tools/.golangci.yml --new-from-rev=origin/main $(GO_PKGS); else $(MAKE) lint; fi

lint:
	@if command -v golangci-lint >/dev/null; then timeout 600 golangci-lint run -c tools/.golangci.yml $(GO_PKGS); else \
	  echo "golangci-lint not installed (CI runs it); falling back to gofmt + go vet"; \
	  test -z "$$(gofmt -l tools maps)" || (echo "gofmt needed:"; gofmt -l tools maps; exit 1); \
	  go vet $(GO_PKGS); fi
