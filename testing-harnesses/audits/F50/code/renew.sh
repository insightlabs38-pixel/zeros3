#!/bin/bash
# F50 lease renewer: every 45 min, bump the Lease line on the remote branch (non-force).
WT=/home/user/wt/f50-lease; BR=audit/f50-distributed-authority; TOK=$(cat /home/user/f50token)
[ -d $WT ] || git -C /home/user/zeros3 worktree add --detach $WT github/$BR >/dev/null 2>&1
cd $WT && git config user.name insightlabs38-pixel && git config user.email insightlabs38@gmail.com
while true; do
  [ -f /home/user/f50tools/STOP ] && { echo "stop $(date -u +%FT%TZ)"; exit 0; }
  for try in 1 2 3 4 5; do
    git fetch -q github $BR && git checkout -q --detach github/$BR || { sleep 20; continue; }
    F=testing-harnesses/audits/F50/STATE.md
    grep -q "Owner token: $TOK" $F || { echo "token mismatch, not renewing"; exit 1; }
    grep -q '^Status: active' $F || { echo "not active, stop"; exit 0; }
    EXP=$(date -u -d '+75 min' +%FT%TZ); NOW=$(date -u +%FT%TZ)
    sed -i "s/^Lease: .*/Lease: held until $EXP (renewed $NOW by owner token); renewed every 45-60 min while active./" $F
    git commit -qam "F50: lease renewal (active)" && git push -q github HEAD:$BR && { echo "renewed to $EXP"; break; }
    sleep 30
  done
  for i in $(seq 1 270); do [ -f /home/user/f50tools/STOP ] && break; sleep 10; done
done
