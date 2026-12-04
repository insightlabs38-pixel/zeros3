#!/bin/bash
# F18 second holdout (H2), exactly the lanes frozen in HOLDOUT.md (second holdout section): fetch, then per family a
# store with cdc, default, addroot, lstart and both lanes (zeros3-gate). Strictly sequential.
cd "$(dirname "$0")/.."
set -u
echo "fetch $(date -u +%T)"
python3 -I code/fetch_f18.py corpus holdout2 || { echo FETCH-FAILED; exit 1; }
cp corpus/manifest-holdout2.tsv raw/manifest-holdout2.tsv
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=holdout2,F18_READ_REPEAT=3"
for fam in three-js lodash-js rollup-node chart-js tsdom-dts; do
  echo "family $fam $(date -u +%T)"
  F18_CORPUS=$PWD/corpus F18_SPLIT=holdout2 F18_FAMILIES=$fam F18_STORE=$PWD/stores/h2-$fam \
    F18_OUT=$PWD/raw/ingest-holdout2.jsonl bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null
  R="$RT,F18_FAMILIES=$fam,GOMEMLIMIT=off,F18_KEEP_STDERR=1"
  code/run_matrix.sh bin/zeros3-gate stores/h2-$fam raw/holdout2.jsonl \
    "$fam:cdc|F18_NOOPT=1,$R|" "$fam:default|$R|" "$fam:addroot|$R,ZEROS3_F18_ADDROOT=1|" \
    "$fam:lstart|$R,ZEROS3_F18_LEVELSTART=1|" "$fam:both|$R,ZEROS3_F18_ADDROOT=1,ZEROS3_F18_LEVELSTART=1|"
  rm -rf stores/h2-$fam
done
echo "HOLDOUT2-DONE $(date -u +%T)"
