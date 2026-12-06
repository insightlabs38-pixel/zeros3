#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=73 ZEROS3_JOURNAL_FORMAT= ZEROS3_NAMESPACE_CHECKPOINT=on
root=$(realpath ../..)
for n in 4096 16384; do
 base="$PWD/ext4/base-$n"
 if test ! -e "$base/FORMAT.json"; then
  if test "$n" = 4096 && test -e "$root/lr136/tmp/ext4/base-j1/FORMAT.json"; then
   mkdir -p "$base"
   cp -a --reflink=auto "$root/lr136/tmp/ext4/base-j1/." "$base/"
  else
   LR137_STORE="$base" LR137_BASE=$n LR137_BUILD=1 taskset -c 4,5 ./lr137.test -test.run '^TestLR137PageStability$' -test.v > "raw/build-$n.log"
  fi
 fi
 LR137_STORE="$base" LR137_BASE=$n LR137_PREP=1 taskset -c 4,5 ./lr137.test -test.run '^TestLR137PageStability$' -test.v > "raw/prep-$n.log"
 for profile in noop early-insert hot scattered boundary-churn append; do
  for seed in 17 43; do
   dest="raw/run-$n-$profile-$seed.log"
   if test -f "$dest" && tail -1 "$dest" | grep -qx PASS; then continue; fi
   clone=$(mktemp -d "$PWD/ext4/clone.XXXXXX")
   cp -a --reflink=auto "$base/." "$clone/"
   if LR137_BASE=$n LR137_SEED=$seed LR137_STORE="$clone" LR137_PROFILE=$profile taskset -c 4,5 ./lr137.test -test.run '^TestLR137PageStability$' -test.v > "$dest"; then
    rm -r "$clone"
   else
    echo "$clone"; exit 1
   fi
  done
 done
done
