---
title: `go build ./maps/<map>` writes a binary into the current directory; check builds with `go vet` or -o
area: go
tags: []
source: a 4.6 MB `justincon_2026` executable committed at the repo root by #123 and #125
---

## What happened

A quick compile check with `go build ./maps/justincon_2026` left an executable named after the package at the
repo root, and `git add -A` committed it in two PRs.

## Why

`go build` of a single main package writes its binary to the current directory.

## Rule

Compile-check with `go vet ./maps/<map>` or `go build -o /dev/null ./maps/<map>`, or just `go run` it. The repo's
.gitignore now lists `/justincon_2026`; look at `git status` before committing.
