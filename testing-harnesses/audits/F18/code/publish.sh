#!/bin/sh
# F18 checkpoint publication helper: copy the F18 working directory's durable files into the publication worktree,
# stage only testing-harnesses/audits/F18, commit with the given subject (body carries run token, lease, source),
# fast-forward push, and verify the remote tip. usage: publish.sh "F18 active: checkpoint (...)" [lease-minutes]
set -eu
SUBJ="$1"; MIN="${2:-45}"
SRC=/home/user/f18; PUB=/home/user/wt/pub; DST=$PUB/testing-harnesses/audits/F18
TOKEN=d9d13c0dbb516f65bd0705e147b37552; SOURCE=48f26a382e7d17e25d8c103a8df2f68284f38b4a
mkdir -p "$DST"
for f in "$SRC"/*.md "$SRC"/*.tsv "$SRC"/*.jsonl; do [ -f "$f" ] && cp "$f" "$DST/"; done
for d in code raw patches; do [ -d "$SRC/$d" ] && mkdir -p "$DST/$d" && cp -r "$SRC/$d/." "$DST/$d/"; done
rm -rf "$DST/code/__pycache__"
python3 -I "$SRC/code/make_manifest.py" "$DST" >/dev/null
cd "$PUB"
git fetch -q origin audit/df-f7-f14
LOCAL=$(git rev-parse HEAD); REMOTE=$(git rev-parse origin/audit/df-f7-f14)
if [ "$LOCAL" != "$REMOTE" ]; then
  if git merge-base --is-ancestor "$LOCAL" "$REMOTE"; then echo "remote advanced; inspect before publishing" >&2; exit 3; fi
  echo "local and remote differ: $LOCAL vs $REMOTE" >&2; exit 3
fi
LEASE=$(date -u -d "+$MIN min" +%Y-%m-%dT%H:%M:%SZ)
if [ "$MIN" = "0" ]; then LEASE=""; fi
git add -- testing-harnesses/audits/F18
if git diff --cached --quiet; then echo "nothing staged"; fi
BODY="Run: $TOKEN"
[ -n "$LEASE" ] && BODY="$BODY
Lease-until: $LEASE"
BODY="$BODY
Source: $SOURCE"
git commit -q --allow-empty -m "$SUBJ" -m "$BODY"
git diff --name-only HEAD~1 HEAD | grep -v '^testing-harnesses/audits/F18/' && { echo "path outside F18 staged" >&2; exit 4; } || true
git push -q origin HEAD:refs/heads/audit/df-f7-f14
git fetch -q origin audit/df-f7-f14
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/audit/df-f7-f14)" ] && echo "pushed $(git rev-parse --short HEAD) lease ${LEASE:-released}"
