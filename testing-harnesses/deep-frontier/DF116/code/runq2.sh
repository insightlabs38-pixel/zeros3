#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
for x in "h-p70x default" "h-p70 hot" "h-p70x hot" "h-p70 default" "h-p31 default" "h-p31x default" "h-p31 hot" "d-pythia default" "d-pythiax default" "c-mix default" "c-rand default"; do
  set -- $x; echo "== $1 $2 cand5"; $B $1 $2 og cand5 | grep -E 'optimize|BYTES.g|CHECK|FAIL|panic'
done
for r in 1 2 3; do for arm in base cand5; do echo "== d-pythia hot $arm r$r"; $B d-pythia hot o $arm | grep -E 'optimize|FAIL'; done; done
