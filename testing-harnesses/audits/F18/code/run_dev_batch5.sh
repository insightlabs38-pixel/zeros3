#!/bin/bash
# F18 dev batch 5: is the per-family gap between the default plan and newest-anchored same-key candidates (esb-elf)
# discovery or search? Per family: exact per-partition oracle on the default candidates, 8 candidates, default
# discovery plus the 4 nearest newer same-key versions (zeros3-gate ZEROS3_F18_ADDNEXT=4), and nextN with the oracle.
# Then the union on the whole dev store (with and without -locality 32).
cd "$(dirname "$0")/.."
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=dev,F18_READ_REPEAT=3,GOMEMLIMIT=off,F18_KEEP_STDERR=1"
for fam in ts-js esb-elf mime-json; do
  F18_CORPUS=$PWD/corpus F18_SPLIT=dev F18_FAMILIES=$fam F18_STORE=$PWD/stores/fam-$fam F18_OUT=$PWD/raw/ingest-fam.jsonl \
    bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null
  R="$RT,F18_FAMILIES=$fam"
  code/run_matrix.sh bin/zeros3-base stores/fam-$fam raw/matrix-fam5.jsonl \
    "$fam:cdc|F18_NOOPT=1,$R|" "$fam:cand8|$R|-candidates 8"
  code/run_matrix.sh bin/zeros3-gate stores/fam-$fam raw/matrix-fam5.jsonl "$fam:addnext4|$R,ZEROS3_F18_ADDNEXT=4|"
  code/run_matrix.sh bin/zeros3-hook stores/fam-$fam raw/matrix-fam5.jsonl "$fam:nextN-oracle|$R,ZEROS3_F18_HOOK=nextN|-algorithm oracle"
  rm -rf stores/fam-$fam
done
code/run_matrix.sh bin/zeros3-gate stores/dev-ingest raw/matrix-gate.jsonl \
  "g-addnext4|$RT,ZEROS3_F18_ADDNEXT=4|" "g-addnext4-loc32|$RT,ZEROS3_F18_ADDNEXT=4|-locality 32"
echo BATCH5-DONE
