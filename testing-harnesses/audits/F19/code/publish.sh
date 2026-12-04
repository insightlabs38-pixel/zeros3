#!/bin/sh
# F19 publication helper: refresh code/ copies of the engine-side harness, regenerate the manifest, stage only
# testing-harnesses/audits/F19, commit with the given subject (body: run token, lease, source), fast-forward push,
# verify the remote tip. usage: publish.sh "F19 active: checkpoint (...)" [lease-minutes; 0 = no lease line]
set -eu
SUBJ="$1"; MIN="${2:-45}"
PUB=/home/user/wt/audit; DST=$PUB/testing-harnesses/audits/F19
TOKEN=9a0594a2b6d0ec83c5273e347580e577; SOURCE=195bb29bddad93460d34be24b7adeec53f66a140
for f in /home/user/wt/eng/zeros3_f19*.go; do [ -f "$f" ] && cp "$f" "$DST/code/"; done
rm -rf "$DST/code/__pycache__"
python3 -I "$DST/code/make_manifest.py" "$DST" >/dev/null
cd "$PUB"
git fetch -q origin audit/df-f7-f14
LOCAL=$(git rev-parse HEAD); REMOTE=$(git rev-parse origin/audit/df-f7-f14)
if [ "$LOCAL" != "$REMOTE" ]; then echo "local and remote differ: $LOCAL vs $REMOTE" >&2; exit 3; fi
git log -1 --format=%B "$REMOTE" | grep -q "Run: $TOKEN" || { echo "remote tip is not this run" >&2; exit 3; }
LEASE=$(date -u -d "+$MIN min" +%Y-%m-%dT%H:%M:%SZ)
[ "$MIN" = "0" ] && LEASE=""
git add -- testing-harnesses/audits/F19
BODY="Run: $TOKEN"
[ -n "$LEASE" ] && BODY="$BODY
Lease-until: $LEASE"
BODY="$BODY
Source: $SOURCE"
git -c user.name=insightlabs38-pixel -c user.email=insightlabs38@gmail.com commit -q --allow-empty -m "$SUBJ" -m "$BODY"
git diff --name-only HEAD~1 HEAD | grep -v '^testing-harnesses/audits/F19/' && { echo "path outside F19 staged" >&2; exit 4; } || true
git push -q origin HEAD:refs/heads/audit/df-f7-f14
git fetch -q origin audit/df-f7-f14
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/audit/df-f7-f14)" ] && echo "pushed $(git rev-parse --short HEAD) lease ${LEASE:-released}"
