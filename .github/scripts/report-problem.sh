#!/usr/bin/env bash
# Report a problem with the automations as ONE open GitHub issue per problem, however often it happens.
#
#   report-problem.sh KEY "Title" "Body text"
#
# KEY is a short stable name for the problem (release-failed, lint-blocked, ...). If an open issue labelled `automation`
# already carries `<!-- automation-problem:KEY -->` the script comments on it (at most once every 12 hours) instead of
# opening a second one. New issues get the labels `automation` and `agent-skip`, so the fixer never picks them up and
# triage never scores them: a person reads and closes them. Needs GH_TOKEN and GITHUB_REPOSITORY. Never fails the caller.
set -uo pipefail
KEY=${1:?key}
TITLE=${2:?title}
BODY=${3:?body}
R=${GITHUB_REPOSITORY:?}
MARK="<!-- automation-problem:$KEY -->"

# the labels, created on first use (a 422 means they exist)
gh api -X POST "repos/$R/labels" -f name=automation -f color=d4c5f9 -f description="A problem the automations ran into" > /dev/null 2>&1 || true
gh api -X POST "repos/$R/labels" -f name=agent-skip -f color=ededed -f description="The agents leave this alone" > /dev/null 2>&1 || true

N=$(gh api --paginate "repos/$R/issues?labels=automation&state=open&per_page=100" \
  --jq ".[] | select(.pull_request | not) | select((.body // \"\") | contains(\"$MARK\")) | .number" 2>/dev/null | head -1)

if [ -n "$N" ]; then
  LAST=$(gh api "repos/$R/issues/$N/comments?per_page=100" --jq '[.[].created_at] | last // empty' 2>/dev/null)
  [ -n "$LAST" ] || LAST=$(gh api "repos/$R/issues/$N" --jq .created_at 2>/dev/null)
  AGE=$(( $(date -u +%s) - $(date -u -d "${LAST:-1970-01-01T00:00:00Z}" +%s) ))
  if [ "$AGE" -lt 43200 ]; then echo "#$N already reports $KEY (last update $((AGE / 60)) min ago): not commenting"; exit 0; fi
  gh api -X POST "repos/$R/issues/$N/comments" -f body="Happened again ($(date -u '+%Y-%m-%d %H:%M UTC')).

$BODY" > /dev/null && echo "commented on #$N ($KEY)" || echo "could not comment on #$N"
  exit 0
fi

gh api -X POST "repos/$R/issues" -f title="$TITLE" -f body="$BODY

---
Filed automatically. It is labelled \`automation\` and \`agent-skip\`: the agents will not work on it. Close it when the problem is fixed; it is filed again if it comes back.

$MARK" -f 'labels[]=automation' -f 'labels[]=agent-skip' --jq '"opened #\(.number) ($KEY)"' || echo "could not open an issue for $KEY"
exit 0
