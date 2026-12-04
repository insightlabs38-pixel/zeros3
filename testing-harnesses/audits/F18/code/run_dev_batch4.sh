#!/bin/bash
# F18 dev batch 4: per-family stores (one family per store) to separate version chains from cross-key deltas:
# CDC only, optimizer defaults (no soft limit), -locality 32, the same-key orientation hooks, and the exact
# depth-2 optimum of the chain model (code/chain_model.py) offered through the plan hook.
cd "$(dirname "$0")/.."
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=dev,F18_READ_REPEAT=3"
for fam in ts-js esb-elf mime-json; do
  F18_CORPUS=$PWD/corpus F18_SPLIT=dev F18_FAMILIES=$fam F18_STORE=$PWD/stores/fam-$fam F18_OUT=$PWD/raw/ingest-fam.jsonl \
    bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null
  R="$RT,F18_FAMILIES=$fam"
  code/run_matrix.sh bin/zeros3-hook stores/fam-$fam raw/matrix-fam.jsonl \
    "$fam:cdc|F18_NOOPT=1,$R|" \
    "$fam:default|GOMEMLIMIT=off,$R|" \
    "$fam:loc32|GOMEMLIMIT=off,$R|-locality 32" \
    "$fam:prev1|GOMEMLIMIT=off,ZEROS3_F18_HOOK=prev1,$R|" \
    "$fam:next1|GOMEMLIMIT=off,ZEROS3_F18_HOOK=next1,$R|" \
    "$fam:prevN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=prevN,$R|" \
    "$fam:nextN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=nextN,$R|" \
    "$fam:model|GOMEMLIMIT=off,ZEROS3_F18_HOOK=plan,ZEROS3_F18_PLAN=$PWD/raw/plan-model-dev.tsv,$R|"
  rm -rf stores/fam-$fam
done
echo BATCH4-DONE
