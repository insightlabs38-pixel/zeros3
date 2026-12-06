#!/usr/bin/env bash
set -euo pipefail
export GOGC=73
root=$(realpath ../..)
for workers in 2 4; do
 for ov in 0 1; do
  fixture="$root/lr140/tmp/ext4/checkpoint"; if test "$ov" = 1; then fixture="$root/lr140/tmp/ext4/overlay"; fi
  for profile in small next medium deep mix; do
   for token in 4:fold 32:fold 128:fold 32:plain; do
    n=${token%:*}; layout=${token#*:}; delim="/"; if test "$layout" = plain; then delim=""; fi
    dest="scheme-raw/$profile-$ov-$n-$layout-w$workers.log"
    if test -f "$dest" && tail -1 "$dest" | grep -qx PASS; then continue; fi
    LR140_ROOT="$fixture" LR140_PROFILE="$profile" LR140_DELIMITER="$delim" LR140_OVERLAY=$ov LR140_SIZE=$n GOMAXPROCS=$workers taskset -c 0-3 ./scheme.test -test.run '^TestMA214Listing$' -test.v > "$dest"
   done
  done
 done
done
