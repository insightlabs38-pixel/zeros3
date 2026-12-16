#!/bin/bash
while pgrep -f runq6.sh > /dev/null; do sleep 10; done
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
export DF116_MAINT_LATER_H=2
for x in "d-pythia default cand7" "h-p31x default cand7" "d-pythia default base"; do
  set -- $x; echo "== $1 $2 $3 later2h"; $B $1 $2 og $3 | grep -E 'optimize|BYTES.g|CHECK|FAIL|panic'; cp /home/user/df116/raw/builds/$1.$2.$3.txt /home/user/df116/raw/builds/$1.$2.$3.later2h.txt
done
