#!/usr/bin/env bash
# Adds one or more items and pushes them to main.
# Run it from the root of a clone of this repo:
#
#   bash scripts/add-item.sh item1.json [item2.json ...]
#
# Each JSON needs id, feed, date, title, summary and links (see README).
# details, news, repo and advisory are optional; the Go check validates them.
# Each file is copied to data/<feed>/<YYYY>/<MM>/<id>.json. An existing file
# is never overwritten. Items only add new files, so a rebase before the push
# can never conflict with another run.
set -euo pipefail

[[ $# -ge 1 ]] || { echo "usage: bash scripts/add-item.sh <item.json>..." >&2; exit 2; }
[[ -f data/feeds.json ]] || { echo "run this from the repo root" >&2; exit 2; }

added=()
for f in "$@"; do
  id=$(jq -er '.id' "$f")
  feed=$(jq -er '.feed' "$f")
  [[ "$id" =~ ^([0-9]{4})-([0-9]{2})-[0-9]{2}-[a-z0-9][a-z0-9-]*$ ]] || { echo "bad id: $id" >&2; exit 1; }
  jq -e --arg f "$feed" 'map(.id) | index($f) != null' data/feeds.json >/dev/null || { echo "unknown feed: $feed" >&2; exit 1; }
  path="data/$feed/${BASH_REMATCH[1]}/${BASH_REMATCH[2]}/$id.json"
  if [[ -e "$path" ]]; then echo "exists, skipped: $path" >&2; continue; fi
  mkdir -p "$(dirname "$path")"
  jq . "$f" > "$path"
  added+=("$path")
done
[[ ${#added[@]} -gt 0 ]] || { echo "nothing to add"; exit 0; }

if command -v go >/dev/null; then go run ./cmd/build -check; fi

git add -- "${added[@]}"
git -c user.name="${GIT_AUTHOR_NAME:-Claude}" -c user.email="${GIT_AUTHOR_EMAIL:-noreply@anthropic.com}" \
  commit -q -m "add ${#added[@]} item(s): $(basename "${added[0]}" .json)"

for try in 1 2 3; do
  if git -c push.negotiate=true push -q origin HEAD:main; then
    printf 'pushed: %s\n' "${added[@]}"
    exit 0
  fi
  echo "push rejected, rebasing (try $try)" >&2
  git fetch -q --depth=50 origin main
  git rebase -q origin/main
done
echo "push failed after 3 tries" >&2
exit 1
