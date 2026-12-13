#!/usr/bin/env bash
# Adds one item to the repo through the GitHub REST API (no clone needed).
#
#   scripts/add-item.sh <item.json>
#
# The JSON must have id, feed, date, title, summary and links (see README).
# The file lands at data/<feed>/<YYYY>/<MM>/<id>.json on main. Creating a new
# file needs no sha, so parallel runs never conflict. If the file already
# exists the API answers 422 and nothing is overwritten.
set -euo pipefail

REPO="${CLAUDE_DUET_REPO:-slymanmrcan/claude-duet-report}"
f="${1:?usage: add-item.sh <item.json>}"

id=$(jq -er '.id' "$f")
feed=$(jq -er '.feed' "$f")
[[ "$id" =~ ^([0-9]{4})-([0-9]{2})-[0-9]{2}-[a-z0-9][a-z0-9-]*$ ]] || { echo "bad id: $id" >&2; exit 1; }
path="data/$feed/${BASH_REMATCH[1]}/${BASH_REMATCH[2]}/$id.json"

gh api -X PUT "repos/$REPO/contents/$path" \
  -f message="add $feed: $(jq -r '.title' "$f" | head -c 60)" \
  -f content="$(base64 -w0 "$f")" \
  -f branch=main \
  --jq '.content.html_url'
