#!/usr/bin/env bash
set -euo pipefail
root=$(realpath ../..)
for n in 24 512 1024; do
 mkdir -p "ext4/pre-$n"
 cp -a --reflink=auto "$root/ma208/tmp/ext4/store-1024-0/." "ext4/pre-$n/"
 MA208_STORE="$PWD/ext4/pre-$n" MA208_N=$n MA208_BUILD=1 taskset -c 2,3 ./base-pair.test -test.run '^TestMA209IncrementalPair$' -test.v > "raw/pair-build-$n.log"
 for round in {0..6}; do
  modes=(base bounded)
  for i in 0 1; do
   m=${modes[$(((i+round)%2))]}
   clone=$(mktemp -d "$PWD/ext4/opaque.XXXXXX")
   cp -a --reflink=auto "ext4/pre-$n/." "$clone/"
   MA208_N=$n MA208_STORE="$clone" MA208_MODE=$m taskset -c 2,3 ./"$m-pair.test" -test.run '^TestMA209IncrementalPair$' -test.v >> "raw/pair-$n.log"
   rm -r "$clone"
  done
 done
done
