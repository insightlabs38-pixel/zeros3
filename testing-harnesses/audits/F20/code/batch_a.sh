#!/bin/sh
# F20 batch A: lifecycle lanes over the dev trace with the v2 build series (bin2).
set -e
F=/home/user/f20; export F20_BIN=$F/bin2
O=${1:-$F/raw/lanes}
T=$F/corpus/trace-dev.tsv
CUR="0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3,18-23:e2"
M1="0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3m,18-23:e2"
L(){ n=$1; shift; s=$(date +%s); python3 -I $F/code/run_lane.py "$n" "$O" "$T" $F/corpus dev "$@"; echo "$n $(( $(date +%s)-s ))s"; }
L static "0-23:e0"
L off "0-23:e0" ZEROS3_PLAN_CACHE=off
L cur "$CUR"
L sem "$CUR" ZEROS3_F20_IDENT=sem
L sem-m1 "$M1" ZEROS3_F20_IDENT=sem
L sem-m1-nc "$M1" ZEROS3_F20_IDENT=sem ZEROS3_F20_CANARY=0
L cur-ret "$CUR" ZEROS3_F20_RETAIN=1
L sem-ret "$CUR" ZEROS3_F20_IDENT=sem ZEROS3_F20_RETAIN=1
L static-ret "0-23:e0" ZEROS3_F20_RETAIN=1
