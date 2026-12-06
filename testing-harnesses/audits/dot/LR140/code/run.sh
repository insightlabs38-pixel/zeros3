#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=73 ZEROS3_NAMESPACE_CHECKPOINT=on ZEROS3_JOURNAL_FORMAT=
base="$PWD/ext4/checkpoint"
if test ! -f "$base/FORMAT.json"; then
 LR140_ROOT="$base" LR140_BUILD=1 taskset -c 2,3 ./exact.test -test.run '^TestLR140Listing$' -test.v > raw/build.log
fi
# The appended overlay follows the identical base seed, not a second ingest.
if test ! -f ext4/overlay/FORMAT.json; then
 mkdir -p ext4/overlay; cp -a --reflink=auto "$base/." ext4/overlay/
 LR140_ROOT="$PWD/ext4/overlay" LR140_APPEND=1 LR140_OVERLAY=1 taskset -c 2,3 ./exact.test -test.run '^TestLR140Listing$' -test.v > raw/overlay.log
fi
for ov in 0 1; do
 root="$base"; if test "$ov" = 1; then root="$PWD/ext4/overlay"; fi
 for profile in small next medium deep mix; do
  for n in 4 32 128; do
   LR140_ROOT="$root" LR140_PROFILE="$profile" LR140_DELIMITER=/ LR140_OVERLAY=$ov LR140_SIZE=$n taskset -c 2,3 ./exact.test -test.run '^TestLR140Listing$' -test.v > "raw/$profile-$ov-$n-fold.log"
  done
  LR140_ROOT="$root" LR140_PROFILE="$profile" LR140_OVERLAY=$ov LR140_SIZE=32 taskset -c 2,3 ./exact.test -test.run '^TestLR140Listing$' -test.v > "raw/$profile-$ov-32-plain.log"
 done
done
