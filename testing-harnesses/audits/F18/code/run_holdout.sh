#!/bin/bash
# F18 holdout run, exactly the lanes frozen in HOLDOUT.md (03:57Z): fetch, ingest, whole-store lanes, per-family V
# stores, pricing and chain model, external controls. Strictly sequential; nothing else runs meanwhile.
cd "$(dirname "$0")/.."
S=/tmp/claude-0/s/528938773551/scratchpad
set -u
echo "fetch $(date -u +%T)"
python3 -I code/fetch_f18.py corpus holdout || { echo FETCH-FAILED; exit 1; }
cp corpus/manifest-holdout.tsv raw/manifest-holdout.tsv
echo "ingest $(date -u +%T)"
F18_CORPUS=$PWD/corpus F18_SPLIT=holdout F18_STORE=$PWD/stores/holdout-ingest F18_OUT=$PWD/raw/ingest-holdout.jsonl \
  bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null || { echo INGEST-FAILED; exit 1; }
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=holdout,F18_READ_REPEAT=3"
O=raw/holdout.jsonl
echo "whole-store lanes $(date -u +%T)"
code/run_matrix.sh bin/zeros3-base stores/holdout-ingest $O \
  "cdc|F18_NOOPT=1,$RT|" "default|$RT|" "limoff|GOMEMLIMIT=off,$RT|" \
  "loc32|GOMEMLIMIT=off,$RT|-locality 32" "cand1|GOMEMLIMIT=off,$RT|-candidates 1"
code/run_matrix.sh bin/zeros3-adapt stores/holdout-ingest $O "adapt|$RT|"
code/run_matrix.sh bin/zeros3-gate stores/holdout-ingest $O \
  "gloc|GOMEMLIMIT=off,ZEROS3_F18_GATE=loc,F18_KEEP_STDERR=1,$RT|" \
  "est1|GOMEMLIMIT=off,ZEROS3_F18_GATE=est1,F18_KEEP_STDERR=1,$RT|" \
  "union|GOMEMLIMIT=off,ZEROS3_F18_ADDNEXT=4,F18_KEEP_STDERR=1,$RT|"
code/run_matrix.sh bin/zeros3-hook stores/holdout-ingest $O \
  "prevN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=prevN,$RT|" "nextN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=nextN,$RT|"
echo "per-family lanes $(date -u +%T)"
for fam in vue-js rdom-js lcss-node bcd-json; do
  F18_CORPUS=$PWD/corpus F18_SPLIT=holdout F18_FAMILIES=$fam F18_STORE=$PWD/stores/hfam-$fam \
    F18_OUT=$PWD/raw/ingest-holdout-fam.jsonl bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null
  R="$RT,F18_FAMILIES=$fam,GOMEMLIMIT=off"
  code/run_matrix.sh bin/zeros3-base stores/hfam-$fam raw/holdout-fam.jsonl \
    "$fam:cdc|F18_NOOPT=1,$R|" "$fam:default|$R|" "$fam:loc32|$R|-locality 32"
  code/run_matrix.sh bin/zeros3-hook stores/hfam-$fam raw/holdout-fam.jsonl "$fam:nextN|$R,ZEROS3_F18_HOOK=nextN|"
  code/run_matrix.sh bin/zeros3-gate stores/hfam-$fam raw/holdout-fam.jsonl \
    "$fam:addnext4|$R,ZEROS3_F18_ADDNEXT=4,F18_KEEP_STDERR=1|"
  rm -rf stores/hfam-$fam
done
echo "pricing $(date -u +%T)"
F18_CORPUS=$PWD/corpus F18_SPLIT=holdout F18_FAMILIES=vue-js,rdom-js,lcss-node,bcd-json F18_OUT=$PWD/raw/price-holdout.jsonl \
  bin/f18.test -test.run '^TestF18Price$' -test.count=1 -test.timeout 0 > raw/price-holdout.log 2>&1
python3 -I code/price_analyze.py raw/price-holdout.jsonl > raw/price-holdout-analysis.txt 2>&1
python3 -I code/chain_model.py raw/price-holdout.jsonl raw/manifest-holdout.tsv corpus/holdout > raw/chain-model-holdout.jsonl 2> raw/chain-model-holdout.log
echo "controls $(date -u +%T)"
python3 -I code/controls.py corpus holdout raw/controls-holdout.jsonl $S/ctl-work
code/restic_lane.sh ext/restic $PWD/corpus holdout $S/restic-work raw/restic-holdout.jsonl
echo "HOLDOUT-DONE $(date -u +%T)"
