#!/bin/sh
# F20 batch C (bin3, research patch 3): semantic identity with the field-aware, revoking canary; executable
# binding with reproducible build flags.
set -e
F=/home/user/f20; export F20_BIN=$F/bin3
O=${1:-$F/raw/lanes}
T=$F/corpus/trace-dev.tsv
CUR="0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3,18-23:e2"
M1="0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3m,18-23:e2"
REP="0-5:r0,6-8:r0p,9-11:r1,12-14:r2,15-17:r3,18-23:r2"
L(){ n=$1; shift; s=$(date +%s); python3 -I $F/code/run_lane.py "$n" "$O" "$T" $F/corpus dev "$@"; echo "$n $(( $(date +%s)-s ))s"; }
L static3 "0-23:e0"
L sem3 "$CUR" ZEROS3_F20_IDENT=sem
L sem3-ret "$CUR" ZEROS3_F20_IDENT=sem ZEROS3_F20_RETAIN=1
L sem3-m1 "$M1" ZEROS3_F20_IDENT=sem
L sem3-m1-ret "$M1" ZEROS3_F20_IDENT=sem ZEROS3_F20_RETAIN=1
L cur-repro "$REP"
L cur-repro-ret "$REP" ZEROS3_F20_RETAIN=1
