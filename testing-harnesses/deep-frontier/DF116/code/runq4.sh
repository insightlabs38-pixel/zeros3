#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
echo "== c-mix oo cache"; $B c-mix default oo cand6 | grep -E 'optimize|BYTES|FAIL|panic'
cp /home/user/df116/raw/builds/c-mix.default.cand6.txt /home/user/df116/raw/builds/c-mix.default.cand6.oo-cache.txt
echo "== c-mix oo nocache"; ZEROS3_PLAN_CACHE=off $B c-mix default oo cand6 | grep -E 'optimize|BYTES|FAIL|panic'
cp /home/user/df116/raw/builds/c-mix.default.cand6.txt /home/user/df116/raw/builds/c-mix.default.cand6.oo-nocache.txt
