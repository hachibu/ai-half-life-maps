#!/usr/bin/env bash
# Triage one issue with a small model. Called by .github/workflows/triage.yml.
#
# The model reads untrusted issue text but has no tools and no repo access: it can only return a verdict from a
# fixed list. This script validates that answer, applies a label from a fixed set and posts a comment it builds
# itself, so the worst a hostile issue can do is pick the wrong label.
#
# Input (environment): ISSUE_NUMBER ISSUE_TITLE ISSUE_BODY AUTHOR ASSOCIATION REPO GH_TOKEN ANTHROPIC_API_KEY
# Optional: TRIAGE_MODEL, TRIAGE_DAILY_CAP, ANTHROPIC_API_URL (tests point this at a local mock).
set -euo pipefail

: "${ISSUE_NUMBER:?}" "${AUTHOR:?}" "${REPO:?}"
MODEL=${TRIAGE_MODEL:-claude-haiku-5-5}
CAP=${TRIAGE_DAILY_CAP:-5}
API=${ANTHROPIC_API_URL:-https://api.anthropic.com}
HERE=$(cd "$(dirname "$0")" && pwd)

label() { gh issue edit "$ISSUE_NUMBER" --repo "$REPO" --add-label "$1" > /dev/null; }
comment() { gh issue comment "$ISSUE_NUMBER" --repo "$REPO" --body "$1" > /dev/null; }

# Labels come from this list only; make sure they exist.
declare -A COLOR=([actionable]=0e8a16 [needs-info]=fbca04 [duplicate]=cfd3d7 [out-of-scope]=cfd3d7 [needs-human]=d93f0b [rate-limited]=d93f0b)
for v in "${!COLOR[@]}"; do
  gh label create "triage:$v" --repo "$REPO" --color "${COLOR[$v]}" --description "Automated triage" 2> /dev/null || true
done

# Per-person daily cap. Repo collaborators are exempt; strangers get no model call past the cap.
case "${ASSOCIATION:-NONE}" in
  OWNER | MEMBER | COLLABORATOR) ;;
  *)
    SINCE=$(date -u -d '24 hours ago' +%Y-%m-%dT%H:%M:%SZ)
    COUNT=$(gh api -X GET search/issues -f q="repo:$REPO is:issue author:$AUTHOR created:>=$SINCE" --jq .total_count)
    if [ "$COUNT" -gt "$CAP" ]; then
      echo "$AUTHOR opened $COUNT issues in 24h (cap $CAP): skipping triage"
      label triage:rate-limited
      exit 0
    fi
    ;;
esac

# Truncate, and send the text as JSON built by jq (never spliced into a shell string).
BODY=$(printf '%s' "${ISSUE_BODY:-}" | head -c 6000)
TITLE=$(printf '%s' "${ISSUE_TITLE:-}" | head -c 300)
REQUEST=$(jq -n --arg model "$MODEL" --rawfile system "$HERE/prompt.md" --arg title "$TITLE" --arg body "$BODY" '{
  model: $model,
  max_tokens: 400,
  system: $system,
  tools: [{
    name: "triage",
    description: "Record the triage result for this issue.",
    input_schema: {
      type: "object",
      properties: {
        verdict: {type: "string", enum: ["actionable", "needs-info", "duplicate", "out-of-scope"]},
        area: {type: "string", enum: ["justincon_2026", "battleaxecombatleague", "tooling", "unknown"]},
        size: {type: "string", enum: ["small", "medium", "large"]},
        reason: {type: "string"},
        questions: {type: "array", items: {type: "string"}}
      },
      required: ["verdict", "area", "size", "reason", "questions"]
    }
  }],
  tool_choice: {type: "tool", name: "triage"},
  messages: [{role: "user", content: ("<issue>\n<title>" + $title + "</title>\n<body>\n" + $body + "\n</body>\n</issue>")}]
}')

if ! RESPONSE=$(curl -sS --fail-with-body --max-time 60 "$API/v1/messages" \
  -H "x-api-key: $ANTHROPIC_API_KEY" -H "anthropic-version: 2023-06-01" -H "content-type: application/json" \
  -d "$REQUEST"); then
  echo "model call failed"
  label triage:needs-human
  exit 0
fi

RESULT=$(printf '%s' "$RESPONSE" | jq -c '[.content[]? | select(.type == "tool_use" and .name == "triage") | .input][0] // empty')
VERDICT=$(printf '%s' "$RESULT" | jq -r '.verdict // empty' 2> /dev/null || true)
case "$VERDICT" in
  actionable | needs-info | duplicate | out-of-scope) ;;
  *)
    echo "unusable model output"
    label triage:needs-human
    exit 0
    ;;
esac

# Model text is untrusted too: one line, no links, no mentions, length-capped.
clean() { tr -d '\r' | tr '\n' ' ' | sed -e 's/@/@ /g' -e 's#https\?://[^ ]*#[link removed]#g' | head -c "$1"; }
AREA=$(printf '%s' "$RESULT" | jq -r '.area' | grep -E '^(justincon_2026|battleaxecombatleague|tooling|unknown)$' || echo unknown)
SIZE=$(printf '%s' "$RESULT" | jq -r '.size' | grep -E '^(small|medium|large)$' || echo unknown)
REASON=$(printf '%s' "$RESULT" | jq -r '.reason // ""' | clean 240)

MSG="**Triage: $VERDICT** (area: \`$AREA\`, size: \`$SIZE\`)

> $REASON"
if [ "$VERDICT" = "needs-info" ]; then
  QUESTIONS=$(printf '%s' "$RESULT" | jq -r '(.questions // [])[:3][]' | while IFS= read -r q; do
    printf -- '- %s\n' "$(printf '%s' "$q" | clean 200)"
  done)
  [ -n "$QUESTIONS" ] && MSG="$MSG

To go further I need:
$QUESTIONS"
fi
MSG="$MSG

<sub>Automated triage by a small model. It only labels and comments; a maintainer decides what happens next.</sub>"

label "triage:$VERDICT"
comment "$MSG"
echo "triaged #$ISSUE_NUMBER as $VERDICT"
