#!/bin/sh
# F20 batch B: cache-off reference on the upgrade schedule, kind ablations (value per byte), budget-bound retention.
set -e
F=/home/user/f20; export F20_BIN=$F/bin2
O=${1:-$F/raw/lanes}
T=$F/corpus/trace-dev.tsv
CUR="0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3,18-23:e2"
L(){ n=$1; shift; s=$(date +%s); python3 -I $F/code/run_lane.py "$n" "$O" "$T" $F/corpus dev "$@"; echo "$n $(( $(date +%s)-s ))s"; }
for k in F D E P L S R N; do
  L static-no$k "0-23:e0" ZEROS3_F20_KINDS=$(echo FDEPLSRN | tr -d $k)
done
L static-b8 "0-23:e0" ZEROS3_PLAN_CACHE=8
L static-b8-ret "0-23:e0" ZEROS3_PLAN_CACHE=8 ZEROS3_F20_RETAIN=1
L off-cur "$CUR" ZEROS3_PLAN_CACHE=off
# F21 gate probe: the same trace with no keep-last-2 prune (pruned bases stay live)
s=$(date +%s); python3 -I $F/code/run_lane.py static-noprune "$O" $F/corpus/trace-dev-noprune.tsv $F/corpus dev "0-23:e0"; echo "static-noprune $(( $(date +%s)-s ))s"
