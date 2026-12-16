#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
echo "== c-mix default base"; $B c-mix default og base | grep -E 'optimize|BYTES.g|CHECK|FAIL|panic'
for r in 1 2; do for arm in base cand5; do echo "== d-pythia default $arm r$r"; $B d-pythia default og $arm | grep -E 'optimize|BYTES.g|FAIL'; done; done
