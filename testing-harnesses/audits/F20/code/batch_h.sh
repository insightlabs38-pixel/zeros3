#!/bin/sh
# F20 holdout lanes (bin3, research patch 3), frozen in HOLDOUT.md before the holdout fetch.
set -e
F=/home/user/f20; export F20_BIN=$F/bin3
O=${1:-$F/raw/holdout}
T=$F/corpus/trace-holdout.tsv; TN=$F/corpus/trace-holdout-noprune.tsv
CUR="0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3,18-23:e2"
M1="0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3m,18-23:e2"
REP="0-5:r0,6-8:r0p,9-11:r1,12-14:r2,15-17:r3,18-23:r2"
L(){ n=$1; t=$2; shift 2; s=$(date +%s); python3 -I $F/code/run_lane.py "$n" "$O" "$t" $F/corpus holdout "$@"; echo "$n $(( $(date +%s)-s ))s"; }
L off-cur "$T" "$CUR" ZEROS3_PLAN_CACHE=off
L static3 "$T" "0-23:e0"
L cur "$T" "$CUR"
L cur-ret "$T" "$CUR" ZEROS3_F20_RETAIN=1
L sem3 "$T" "$CUR" ZEROS3_F20_IDENT=sem
L sem3-ret "$T" "$CUR" ZEROS3_F20_IDENT=sem ZEROS3_F20_RETAIN=1
L sem3-m1 "$T" "$M1" ZEROS3_F20_IDENT=sem
L cur-repro "$T" "$REP"
L static-noprune "$TN" "0-23:e0"
