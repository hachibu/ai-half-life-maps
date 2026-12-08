---
title: Never let a workflow update a PR branch with the Actions token; the branch's author must be the owner so checks run without approval
area: github
tags: []
source: #167 and #169, green but unmerged after automerge brought them up to date
---

## What happened

Automerge updated a PR branch that was behind `main` using the Actions token. The new commit was the bot's, so GitHub held
the PR's `pr-compile-maps` run for a person's approval. A `pr-compile-maps` started by dispatch passed but did not satisfy the ruleset
("Required status check map-check is expected"), and its completion did not start the automerge run again, so the PRs stayed
open until the owner clicked approve.

## Why

Events made with the Actions token do not start workflows normally, and runs for bot-made commits wait for approval. A check
run by workflow_dispatch is not the PR's own check.

## Rule

Nothing that merges updates a branch (the old automerge workflow never did; GitHub's auto-merge does not either). The fixer agent (which pushes as the owner) merges `main` into its own PRs,
one at a time, because the ruleset requires branches to be up to date.
