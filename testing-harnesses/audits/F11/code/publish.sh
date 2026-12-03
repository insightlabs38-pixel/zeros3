#!/usr/bin/env bash
# publish.sh SUBJECT [BODY]: commit only testing-harnesses/audits/F11 on audit/df-f7-f14 and push fast-forward.
# On a rejected push the unpublished local commit is undone with reset --soft (changes kept staged),
# the branch is fast-forwarded to the fetched remote tip, and the commit is recreated. Never forces.
set -euo pipefail
cd /home/user/audit
subj=$1; body=${2:-}
ID=(-c user.name=insightlabs38-pixel -c user.email=insightlabs38@gmail.com)
fetch() { for i in 1 2 3 4; do git fetch -q origin refs/heads/audit/df-f7-f14:refs/remotes/origin/audit/df-f7-f14 && return 0; sleep $((2**i)); done; return 1; }
for attempt in 1 2 3 4 5; do
  fetch
  # remote changes since our base must not touch our directory
  if git diff --name-only HEAD origin/audit/df-f7-f14 -- testing-harnesses/audits/F11 | grep -q . && ! git merge-base --is-ancestor origin/audit/df-f7-f14 HEAD; then
    echo "remote changed testing-harnesses/audits/F11: stop"; exit 3; fi
  git merge -q --ff-only origin/audit/df-f7-f14
  git add -A -- testing-harnesses/audits/F11
  if git diff --cached --name-only | grep -v '^testing-harnesses/audits/F11/' | grep -q .; then echo "staged path outside F11: stop"; exit 4; fi
  git diff --cached --quiet && { echo "nothing to commit"; exit 0; }
  git "${ID[@]}" commit -q -m "$subj" ${body:+-m "$body"}
  if git push -q origin HEAD:refs/heads/audit/df-f7-f14 2>/tmp/claude-0/push.err; then
    fetch; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/audit/df-f7-f14)" ] || { echo "remote tip differs after push"; exit 5; }
    git log -1 --format='%h %an <%ae> | %cn <%ce> %s'
    git diff --name-only 6e2496619e7ff0a93f32c761176511223993fc01 HEAD | grep -v -E '^testing-harnesses/audits/F(7|8|9|10|11|12|13|14)/' | head -3 || true
    exit 0
  fi
  cat /tmp/claude-0/push.err; git reset -q --soft HEAD~1; sleep $((attempt*3))
done
echo "push failed after retries"; exit 6
