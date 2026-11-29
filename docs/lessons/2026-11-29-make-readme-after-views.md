---
title: Run `make readme` after adding, renaming or removing a view or a map, or CI's plan job fails
area: workflow
tags: []
source: #103 failed CI with "README out of date" after adding a view
---

## What happened

A PR added a preview view and failed CI's plan job: the README's screenshot table lists every view, and it was
out of date.

## Why

`ci readme --check` compares the READMEs with what `make readme` would write: the maps table, each map's
screenshot section and the lessons index in AGENTS.md.

## Rule

After adding, renaming or removing a view, a map or a lesson: `make readme`, and commit what it changed.
