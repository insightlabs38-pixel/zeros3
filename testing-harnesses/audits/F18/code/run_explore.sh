#!/bin/bash
# F18 post-holdout exploratory lanes (not ruled on; the holdout is already used): forced-root candidate (ADDROOT),
# level-start search (LEVELSTART) and both, on per-family stores of the dev and holdout splits and on both whole
# stores. One binary (zeros3-gate) for every lane; strictly sequential.
cd "$(dirname "$0")/.."
set -u
G=bin/zeros3-gate
for spec in dev:esb-elf dev:mime-json dev:ts-js holdout:vue-js holdout:rdom-js holdout:lcss-node holdout:bcd-json; do
  split=${spec%%:*}; fam=${spec#*:}
  echo "family $fam $(date -u +%T)"
  RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=$split,F18_READ_REPEAT=3"
  F18_CORPUS=$PWD/corpus F18_SPLIT=$split F18_FAMILIES=$fam F18_STORE=$PWD/stores/xfam-$fam \
    F18_OUT=$PWD/raw/ingest-explore-fam.jsonl bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null
  R="$RT,F18_FAMILIES=$fam,GOMEMLIMIT=off,F18_KEEP_STDERR=1"
  code/run_matrix.sh $G stores/xfam-$fam raw/explore-fam.jsonl \
    "$fam:default|$R|" "$fam:addroot|$R,ZEROS3_F18_ADDROOT=1|" "$fam:lstart|$R,ZEROS3_F18_LEVELSTART=1|" \
    "$fam:addroot+lstart|$R,ZEROS3_F18_ADDROOT=1,ZEROS3_F18_LEVELSTART=1|" \
    "$fam:addnext4|$R,ZEROS3_F18_ADDNEXT=4|" "$fam:addnext4+lstart|$R,ZEROS3_F18_ADDNEXT=4,ZEROS3_F18_LEVELSTART=1|"
  rm -rf stores/xfam-$fam
done
echo "whole stores $(date -u +%T)"
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_READ_REPEAT=3,GOMEMLIMIT=off,F18_KEEP_STDERR=1"
code/run_matrix.sh $G stores/holdout-ingest raw/explore.jsonl \
  "h:addroot|$RT,F18_SPLIT=holdout,ZEROS3_F18_ADDROOT=1|" \
  "h:addroot+lstart|$RT,F18_SPLIT=holdout,ZEROS3_F18_ADDROOT=1,ZEROS3_F18_LEVELSTART=1|"
code/run_matrix.sh $G stores/dev-ingest raw/explore.jsonl "d:addroot|$RT,F18_SPLIT=dev,ZEROS3_F18_ADDROOT=1|"
echo "EXPLORE-DONE $(date -u +%T)"
