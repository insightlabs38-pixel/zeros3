#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
export DF116_MAINT_LATER_H=2
for arm in base cand7; do echo "== c-mix default og later2h $arm"; $B c-mix default og $arm | grep -E 'optimize|MAINT|BYTES.g|CHECK|FAIL|panic'; cp /home/user/df116/raw/builds/c-mix.default.$arm.txt /home/user/df116/raw/builds/c-mix.default.$arm.later2h.txt; done
