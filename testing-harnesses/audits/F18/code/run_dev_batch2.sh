#!/bin/bash
# F18 dev batch 2: adaptive soft limit, peak heap profile, optimizer knob ablation and same-key orientation hooks.
# Knob and hook lanes run without the soft limit (GOMEMLIMIT=off) so collector cost does not mask planning cost,
# and each lane reads every object back (TestF18Read).
cd "$(dirname "$0")/.."
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=dev"
code/run_matrix.sh bin/zeros3-adapt stores/dev-ingest raw/matrix-adapt.jsonl 'adapt-default||'
code/run_matrix.sh bin/zeros3-hook stores/dev-ingest raw/matrix-adapt.jsonl "heap-limoff|GOMEMLIMIT=off,ZEROS3_F18_HEAPPROFILE=$PWD/raw/heap-dev.pprof|"
code/run_matrix.sh bin/zeros3-base stores/dev-ingest raw/matrix-knobs.jsonl \
  "cdc-read|F18_NOOPT=1,$RT|" \
  "k-default|GOMEMLIMIT=off,$RT|" \
  "k-cand1|GOMEMLIMIT=off,$RT|-candidates 1" \
  "k-loc32|GOMEMLIMIT=off,$RT|-locality 32" \
  "k-cand1-loc32|GOMEMLIMIT=off,$RT|-candidates 1 -locality 32" \
  "k-sketch|GOMEMLIMIT=off,$RT|-discovery sketch" \
  "k-retain|GOMEMLIMIT=off,$RT|-retain-delta-plans" \
  "k-nocache|GOMEMLIMIT=off,ZEROS3_PLAN_CACHE=off,$RT|" \
  "k-fast|GOMEMLIMIT=off,$RT|-candidates 1 -locality 32 -retain-delta-plans"
code/run_matrix.sh bin/zeros3-hook stores/dev-ingest raw/matrix-hooks.jsonl \
  "h-prev1|GOMEMLIMIT=off,ZEROS3_F18_HOOK=prev1,$RT|" \
  "h-next1|GOMEMLIMIT=off,ZEROS3_F18_HOOK=next1,$RT|" \
  "h-prevN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=prevN,$RT|" \
  "h-nextN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=nextN,$RT|" \
  "h-plan|GOMEMLIMIT=off,ZEROS3_F18_HOOK=plan,ZEROS3_F18_PLAN=$PWD/raw/plan-dev.tsv,$RT|"
echo BATCH2-DONE
