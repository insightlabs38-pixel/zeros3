#!/bin/bash
# F24 checkpoint: renew lease, commit F24-scoped changes, push, verify.
# usage: checkpoint.sh "<subject suffix>"   (subject is always "F24 active: checkpoint")
set -euo pipefail
PUB=/home/user/pub
DIR=testing-harnesses/audits/F24
TOK=$(cat /home/user/F24_TOKEN)
SRC=a43758fb9a605e0da132f2e5d9fc9589ea12a7dc
SUBJ=${SUBJ:-"F24 active: checkpoint"}
NOTE=${1:-}
exec 9>/home/user/f24/ckpt.lock; flock -w 300 9
cd "$PUB"
git fetch -q origin audit/df-f7-f14
REMOTE=$(git rev-parse origin/audit/df-f7-f14)
LOCAL=$(git rev-parse HEAD)
if [ "$REMOTE" != "$LOCAL" ]; then
  echo "REMOTE TIP MOVED: remote $REMOTE local $LOCAL" >&2
  git log --oneline "$LOCAL..$REMOTE" >&2 || true
  exit 3
fi
RTOK=$(git show "$REMOTE:$DIR/STATE.md" | sed -n 's/.*Run token \([0-9a-f]*\).*/\1/p' | head -1)
if [ "$RTOK" != "$TOK" ]; then echo "TOKEN MISMATCH on remote STATE: $RTOK" >&2; exit 4; fi
LEASE=$(date -u -d '+45 min' +%Y-%m-%dT%H:%M:%SZ)
sed -i "s/Lease until [0-9TZ:-]*/Lease until $LEASE/" "$DIR/STATE.md"
git add -- "$DIR"
# refuse anything staged outside F24
if git diff --cached --name-only | grep -v "^$DIR/" ; then echo "STAGED OUTSIDE F24" >&2; exit 5; fi
BODY="Run: $TOK
Lease-until: $LEASE
Source: $SRC"
[ -n "$NOTE" ] && BODY="$NOTE
$BODY"
git commit -q -m "$SUBJ" -m "$BODY"
for i in 1 2 3 4; do
  if git push -q origin HEAD:refs/heads/audit/df-f7-f14 2>/tmp/push.err; then break; fi
  cat /tmp/push.err >&2; sleep $((i*4))
  git fetch -q origin audit/df-f7-f14
  if [ "$(git rev-parse origin/audit/df-f7-f14)" = "$(git rev-parse HEAD)" ]; then echo "push response lost but accepted"; break; fi
done
git fetch -q origin audit/df-f7-f14
[ "$(git rev-parse origin/audit/df-f7-f14)" = "$(git rev-parse HEAD)" ] || { echo "PUSH NOT VERIFIED" >&2; exit 6; }
echo "pushed $(git rev-parse --short=8 HEAD) lease $LEASE"
git log -1 --format='%an <%ae> | %cn <%ce>'
