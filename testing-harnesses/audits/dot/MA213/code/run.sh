#!/usr/bin/env bash
set -euo pipefail
root=$(realpath ../..)
export GOMAXPROCS=2 GOGC=73
for profile in early-insert hot boundary-churn; do
 dest="$PWD/ext4/base-$profile"
 mkdir -p "$dest" "$PWD/exports/$profile"
 cp -a --reflink=auto "$root/lr137/tmp/ext4/base-16384/." "$dest/"
 LR139_EXPORT="$PWD/exports/$profile" LR137_STORE="$dest" LR137_BASE=16384 LR137_PROFILE=$profile LR137_SEED=43 taskset -c 4,5 "$root/ma212/tmp/fill.test" -test.run '^TestLR139ExactPages$' -test.v > "raw/build-$profile.log"
 cmp "$dest/journal/namespace-v4.zck" "$PWD/exports/$profile/g-03.v4"
 for rep in 0 1 2 3 4 5; do
  limits=(0 4096 16384)
  for i in 0 1 2; do
   cap=${limits[$(((i+rep)%3))]}
   clone=$(mktemp -d "$PWD/ext4/qual.XXXXXX")
   cp -a --reflink=auto "$dest/." "$clone/"
   if MA213_ROOT="$clone" MA213_PRIOR="$PWD/exports/$profile/g-02.v4" MA213_CAP=$cap taskset -c 4,5 ./ma213.test -test.run '^TestMA213Padding$' -test.v >> "raw/native-$profile.log"; then
    rm -r "$clone"
   else
    echo "$clone"; exit 1
   fi
  done
 done
done
