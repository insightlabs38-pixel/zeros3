#!/bin/bash
# wait for screen2, then replication screen on gosrc at 20/1000: base, cand2, cand2 (A/A)
until [ "$(wc -l </tmp/df86/raw/screen2.jsonl)" -ge 24 ] && ! pgrep -f 'zeros3-base sync' >/dev/null; do sleep 5; done
sleep 3
export W=/tmp/df86/w T=/tmp/df86/bin D=/home/user/zeros3/testing-harnesses/deep-frontier/DF86/code
for z in base cand2 cand2; do
  ZB=/tmp/df86/bin/zeros3-$z $D/repl.sh $z-gosrc-20 /tmp/df86/trees/gosrc 20 1000
done
