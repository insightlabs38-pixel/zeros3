#!/usr/bin/env bash
set -euo pipefail
root=$(realpath ../..)
export GOMAXPROCS=2 GOGC=73
for ov in 0 1; do
 fixture="$root/lr140/tmp/ext4/checkpoint"; if test "$ov" = 1; then fixture="$root/lr140/tmp/ext4/overlay"; fi
 for profile in medium deep mix; do
  for token in 1:plain 4:plain 16:plain 128:plain 1000:plain 32:fold; do
   n=${token%:*}; kind=${token#*:}; delim=""; if test "$kind" = fold; then delim="/"; fi
   dest="raw/$profile-$ov-$n-$kind.log"
   if test -f "$dest" && tail -1 "$dest" | grep -qx PASS; then continue; fi
   LR140_ROOT="$fixture" LR140_PROFILE="$profile" LR140_DELIMITER="$delim" LR140_OVERLAY=$ov LR140_SIZE=$n taskset -c 2,3 ./lr141.test -test.run '^TestLR141Listing$' -test.v > "$dest"
  done
 done
done
