#!/usr/bin/env bash
set -euo pipefail
root=$(realpath ../..)
export GOGC=73 ZEROS3_JOURNAL_FORMAT= ZEROS3_NAMESPACE_CHECKPOINT=on
for prof in small mixed; do
 for n in 1 12 36; do
  if test "$prof" = mixed && test "$n" != 36; then continue; fi
  store="$PWD/ext4/$prof-$n"
  if test ! -f "$store/FORMAT.json"; then
   mkdir -p "$store"
   cp -a --reflink=auto "$root/ma208/tmp/ext4/store-1024-0/." "$store/"
   MA210_BUILD=1 MA210_STORE="$store" MA210_PROFILE=$prof MA210_SEGMENTS=$n GOMAXPROCS=2 taskset -c 0,1 ./base.test -test.run '^TestMA210SealOpen$' -test.v > "raw/build-$prof-$n.log"
  fi
  for cp in 0 1; do
   for jobs in 1 4; do
    modes=(base bounded fused combined)
    dest="raw/native-$prof-$n-$cp-$jobs.log"
    if test -f "$dest" && test "$(grep -cx PASS "$dest")" = 16; then continue; fi
    > "$dest"
    for round in 0 1 2 3; do
     for i in 0 1 2 3; do
      m=${modes[$(((round+i)%4))]}
      MA210_MODE=$m MA210_NO_CHECKPOINT=$cp MA210_STORE="$store" MA210_PROFILE=$prof MA210_SEGMENTS=$n GOMAXPROCS=$jobs taskset -c 0-3 ./"$m.test" -test.run '^TestMA210SealOpen$' -test.v >> "$dest"
     done
    done
   done
  done
 done
done
