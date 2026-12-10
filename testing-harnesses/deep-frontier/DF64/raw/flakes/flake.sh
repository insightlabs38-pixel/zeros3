#!/bin/bash
# flake.sh <rounds> <test regex> : alternate DF59/DF63/DF64 race binaries under the authority hook
S=/tmp/claude-0/-home-user-zeros3/0d2fd69e-c44b-5399-9c84-b7811cb218b6/scratchpad
for r in $(seq 1 $1); do for n in df59 df63 df64; do
  d=$S/wt-$n; [ $n = df64 ] && d=/home/user/zeros3
  out=$(cd $d && ZEROS3_G1_RETIRE_ALL=1 $S/race-$n.test -test.run "$2" -test.count 1 2>&1)
  if echo "$out" | grep -q '^PASS$'; then echo "$n pass"; else echo "$n FAIL $(echo "$out" | grep -m1 -E '_test.go:[0-9]+:|^panic|fatal error|DATA RACE' | cut -c1-160)"; fi
done; done
