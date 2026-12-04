#!/bin/bash
# F18 dev batch 3: peak heap profile of optimize alone, CPU profile without the soft limit, and the knob and hook
# lanes again with the corrected read-back harness (second CPU sample of each lane).
cd "$(dirname "$0")/.."
rm -rf stores/heap && cp -a stores/dev-ingest stores/heap
GOMEMLIMIT=off ZEROS3_F18_HEAPPROFILE=$PWD/raw/heap-dev-optimize.pprof bin/zeros3-hook authority optimize -store stores/heap -apply > raw/heap-dev-optimize.json 2>/dev/null
rm -rf stores/heap
GOMEMLIMIT=off python3 -I code/engine_lane.py bin/zeros3-prof stores/dev-ingest stores/work-prof raw/engine-dev-limoff-prof.jsonl limoff-prof raw/prof-dev-limoff.pprof
rm -rf stores/work-prof
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=dev"
code/run_matrix.sh bin/zeros3-base stores/dev-ingest raw/matrix-knobs2.jsonl \
  "k-default|GOMEMLIMIT=off,$RT|" \
  "k-cand1|GOMEMLIMIT=off,$RT|-candidates 1" \
  "k-loc32|GOMEMLIMIT=off,$RT|-locality 32" \
  "k-cand1-loc32|GOMEMLIMIT=off,$RT|-candidates 1 -locality 32" \
  "k-sketch|GOMEMLIMIT=off,$RT|-discovery sketch" \
  "k-retain|GOMEMLIMIT=off,$RT|-retain-delta-plans" \
  "k-fast|GOMEMLIMIT=off,$RT|-candidates 1 -locality 32 -retain-delta-plans"
code/run_matrix.sh bin/zeros3-hook stores/dev-ingest raw/matrix-hooks2.jsonl \
  "h-prev1|GOMEMLIMIT=off,ZEROS3_F18_HOOK=prev1,$RT|" \
  "h-next1|GOMEMLIMIT=off,ZEROS3_F18_HOOK=next1,$RT|" \
  "h-prevN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=prevN,$RT|" \
  "h-nextN|GOMEMLIMIT=off,ZEROS3_F18_HOOK=nextN,$RT|" \
  "h-plan|GOMEMLIMIT=off,ZEROS3_F18_HOOK=plan,ZEROS3_F18_PLAN=$PWD/raw/plan-dev.tsv,$RT|"
echo BATCH3-DONE
