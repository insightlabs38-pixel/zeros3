#!/usr/bin/env bash
set -euo pipefail
root=$(realpath ../..)
export GOMAXPROCS=2 GOGC=73 ZEROS3_JOURNAL_FORMAT= ZEROS3_NAMESPACE_CHECKPOINT=on
modes=(base direct predigest bounded combined)
for n in 128 1024 12000; do
 for round in {0..9}; do
  for i in 0 1 2 3 4; do
   mode=${modes[$(((i+round)%5))]}
   clone=$(mktemp -d "$PWD/ext4/clone.XXXXXX")
   cp -a --reflink=auto "$root/ma208/tmp/ext4/store-$n-0/." "$clone/"
   if MA208_STORE="$clone" MA208_N=$n MA208_MODE=$mode taskset -c 0,1 ./"$mode.test" -test.run '^TestMA209Seal$' -test.v >> "raw/native-$n.log"; then
    rm -r "$clone"
   else
    printf 'failure clone %s\n' "$clone"
    exit 1
   fi
  done
 done
done
