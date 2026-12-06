#!/usr/bin/env bash
# Merge one pull request if every rule allows it; otherwise say why and leave it alone. Called by automerge.yml (from main's
# copy, never from the pull request) with the PR number. Needs GH_TOKEN and GITHUB_REPOSITORY.
#
# Rules, in order: the PR is open, from a branch of this repo, not a draft, not on hold; its author is the owner, a member or a
# collaborator (author_association from the API); it touches no shared infrastructure (a PR's own copy of the checks runs on that
# PR, so letting it change them would let it approve itself); main is not red (the last finished release run did not fail);
# map-check passed on the head commit; the branch is up to date with its base (the ruleset requires it, and this script never
# updates a branch: the fixer agent does, with the owner's account, so GitHub runs the checks without asking anyone).
# Then it squash-merges, closes the issues the PR names, deletes the branch and starts the release (a merge made with the Actions
# token starts no push workflows).
set -euo pipefail
N=$1
R=$GITHUB_REPOSITORY
PR=$(gh api "repos/$R/pulls/$N")
field() { echo "$PR" | jq -r "$1"; }

[ "$(field .state)" = open ] || { echo "#$N is not open"; exit 0; }
[ "$(field .head.repo.full_name)" = "$R" ] || { echo "#$N is from a fork"; exit 0; }
[ "$(field .draft)" = false ] || { echo "#$N is a draft"; exit 0; }
if echo "$PR" | jq -e '[.labels[].name] | index("hold")' > /dev/null; then echo "#$N is on hold"; exit 0; fi
ASSOC=$(field .author_association)
case "$ASSOC" in OWNER | COLLABORATOR | MEMBER) ;; *) echo "#$N (author $ASSOC) is not by the owner or a collaborator: a human merges it"; exit 0 ;; esac

gh api --paginate "repos/$R/pulls/$N/files" --jq '.[] | .filename, (.previous_filename // empty)' > files.txt
if grep -Eq '^(\.github/|tools/|Makefile$|AGENTS\.md$|CLAUDE\.md$)' files.txt; then
  echo "#$N touches shared infrastructure: a human merges it"
  grep -E '^(\.github/|tools/|Makefile$|AGENTS\.md$|CLAUDE\.md$)' files.txt
  exit 0
fi

# Pause while main is red. The resume job lifts the label after a release succeeds.
LAST=$(gh api "repos/$R/actions/workflows/release.yml/runs?branch=main&status=completed&per_page=1" --jq '.workflow_runs[0].conclusion // "none"')
case "$LAST" in
  failure | timed_out)
    echo "main is red (the last finished release run: $LAST): #$N waits until a release succeeds"
    gh api -X POST "repos/$R/issues/$N/labels" -f 'labels[]=waiting-main' > /dev/null || true
    exit 0 ;;
esac

SHA=$(field .head.sha)
BASE=$(field .base.ref)
CHECK=$(gh api "repos/$R/commits/$SHA/check-runs?per_page=100" --jq '[.check_runs[] | select(.name == "map-check")] | sort_by(.completed_at) | last | .conclusion // "none"')
[ "$CHECK" = success ] || { echo "map-check on $SHA is '$CHECK': not merging #$N"; exit 0; }
if [ "$(gh api "repos/$R/compare/$BASE...$SHA" --jq .behind_by)" -gt 0 ]; then
  echo "#$N is behind $BASE: it has to be brought up to date first (the fixer agent does that); not merging"
  exit 0
fi

if ! gh api -X PUT "repos/$R/pulls/$N/merge" -f merge_method=squash -f sha="$SHA" -f commit_title="$(field .title) (#$N)" > /dev/null 2> err.txt; then
  echo "could not merge #$N"; cat err.txt; exit 1
fi
echo "merged #$N"

# GitHub did not close the issue of a PR merged by this workflow, so close the issues the PR names ("Fixes #N", "Closes #N",
# "Resolves #N"). The PR's author is trusted, so its text may name them.
for ISSUE in $(field '.body // ""' | grep -oiE '\b(fix|fixes|fixed|close|closes|closed|resolve|resolves|resolved):? +#[0-9]+' | grep -oE '[0-9]+$' | sort -un); do
  STATE=$(gh api "repos/$R/issues/$ISSUE" --jq '.state + (if .pull_request then "-pr" else "" end)') || { echo "could not read #$ISSUE: not closing it"; continue; }
  if [ "$STATE" = open ]; then
    gh api -X PATCH "repos/$R/issues/$ISSUE" -f state=closed -f state_reason=completed > /dev/null && echo "closed #$ISSUE" || echo "could not close #$ISSUE"
  fi
done
gh api -X DELETE "repos/$R/git/refs/heads/$(field .head.ref)" || true
gh api -X POST "repos/$R/actions/workflows/release.yml/dispatches" -f ref=main
