#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=73 ZEROS3_JOURNAL_FORMAT= ZEROS3_NAMESPACE_CHECKPOINT=on
for uniqueness in 0 1; do
 store="$PWD/ext4/u-$uniqueness"
 if test ! -e "$store/FORMAT.json"; then
  MA215_ROOT="$store" MA216_BUILD=1 MA216_UNIQUE=$uniqueness taskset -c 2,3 ./ma216.test -test.run '^TestMA216SignedListFields$' -test.v > "raw/build-$uniqueness.log"
 fi
 for n in 16 128 1000; do
  MA215_ROOT="$store" MA215_PROFILE=mixed MA215_SIZE=$n MA215_FOLDED=0 taskset -c 2,3 ./ma216.test -test.run '^TestMA216SignedListFields$' -test.v > "raw/signed-$uniqueness-$n.log"
 done
 MA215_ROOT="$store" MA215_PROFILE=mixed MA215_SIZE=32 MA215_FOLDED=1 taskset -c 2,3 ./ma216.test -test.run '^TestMA216SignedListFields$' -test.v > "raw/signed-$uniqueness-fold.log"
done
