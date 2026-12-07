#!/usr/bin/env bash
# checkpoint.sh SUBJECT_KIND "body line" : copy /home/user/f23/{code,raw,...} into the
# publication worktree's F23 dir, renew the lease in STATE.md, commit with
# the exact identity and push HEAD:refs/heads/audit/df-f7-f14; verify.
set -eu
KIND=$1; MSG=$2
PUB=/home/user/pub; D=$PUB/testing-harnesses/audits/F23; SRC=/home/user/f23
TOKEN=$(cat /home/user/F23_TOKEN)
cd $PUB
git fetch -q origin audit/df-f7-f14
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/audit/df-f7-f14)" ] || { echo "remote moved: $(git log --oneline -3 origin/audit/df-f7-f14)"; exit 2; }
git log -1 --format=%B origin/audit/df-f7-f14 | grep -q "Run: $TOKEN" || { echo "lease token mismatch on remote tip"; exit 3; }
mkdir -p $D
cp -a $SRC/pub/. $D/
cp $SRC/pub/STATE.md $D/STATE.md
LEASE=$(date -u -d '+45 min' +%Y-%m-%dT%H:%M:%SZ)
sed -i "s/^Status: ACTIVE.*/Status: ACTIVE (checkpoint $(date -u +%Y-%m-%dT%H:%M:%SZ)). Run token $TOKEN. Lease-until $LEASE./" $D/STATE.md
cp $D/STATE.md $SRC/pub/STATE.md
git add -- testing-harnesses/audits/F23
git diff --cached --name-only | grep -v '^testing-harnesses/audits/F23/' && { echo "staged outside F23"; exit 4; }
git -c user.name=insightlabs38-pixel -c user.email=insightlabs38@gmail.com commit -q -m "F23 active: $KIND" -m "$MSG" -m "Run: $TOKEN
Lease-until: $LEASE
Source: 3ab035dd3ea4498716bac3b1bdce51359120dfa5"
for i in 1 2 3 4; do git push -q origin HEAD:refs/heads/audit/df-f7-f14 && break; sleep $((i*2)); done
git fetch -q origin audit/df-f7-f14
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/audit/df-f7-f14)" ] && echo "pushed $(git rev-parse --short HEAD) lease $LEASE" || { echo "push not verified"; exit 5; }
