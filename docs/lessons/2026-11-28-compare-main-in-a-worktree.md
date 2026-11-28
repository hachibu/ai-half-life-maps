---
title: Compare against main in a temporary worktree, never with git stash
area: workflow
tags: [battleaxecombatleague]
source: battleaxecombatleague interactive events
---

## What happened

To check whether a compiler warning was new, I stashed my changes and built `main`. The build failed, because
`git stash` leaves untracked files (the new `interactive.go`) behind, so the "main" tree was half my branch. The
`&&` chain stopped before `git stash pop`, which left my work sitting in the stash.

## Why

`git stash` only takes tracked changes. A new file stays in the tree, and an error between stash and pop leaves
the rest of the work stashed.

## Rule

Build `main` in its own worktree (`git worktree add /tmp/mainwt FETCH_HEAD`, then `git worktree remove` it), and
leave your branch's tree alone.
