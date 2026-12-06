#!/usr/bin/env bash
set -euo pipefail
root=$(realpath ../..)
export GOMAXPROCS=2 GOGC=73
for ov in 0 1; do
 fixture="$root/lr140/tmp/ext4/checkpoint"; if test "$ov" = 1; then fixture="$root/lr140/tmp/ext4/overlay"; fi
 for prof in small medium deep mix; do
  for token in 16:0 128:0 1000:0 32:1;do
   n=${token%:*}; folded=${token#*:}
   dest="raw/signed-$prof-$ov-$n-$folded.log"
   if test -f "$dest" && tail -1 "$dest" | grep -qx PASS; then continue; fi
   MA215_ROOT="$fixture" MA215_PROFILE=$prof MA215_SIZE=$n MA215_FOLDED=$folded taskset -c 0,1 ./ma215.test -test.run '^TestMA215SignedListOwnership$' -test.v > "$dest"
  done
 done
done
