#!/bin/bash
# Exploratory (post-holdout) latency follow-up for H5: longer conc-1 lanes, more reps.
# Arms: A=zeros3-df48 (-trimpath), A2=DF48 built like B (no -trimpath), B=zeros3-f22p, C=B presize off.
# usage: latrun.sh OUTDIR [reps] [n]
set -u
OUT=$1; REPS=${2:-5}; N=${3:-8000}; IOB=/home/user/bin/iobench; W=/home/user/runs/lat; R=$OUT/lat.jsonl
mkdir -p "$OUT" "$W"
arms=(A A2 B C)
for rep in $(seq 1 $REPS); do
  for k in 0 1 2 3; do
    a=${arms[$(( (k + rep - 1) % 4 ))]}; env=""
    case $a in A) bin=/home/user/bin/zeros3-df48;; A2) bin=/home/user/bin/zeros3-df48-nt;; B) bin=/home/user/bin/zeros3-f22p;; C) bin=/home/user/bin/zeros3-f22p; env="-env ZEROS3_SEG_PRESIZE=off";; esac
    S=$W/s-$a-$rep
    $IOB put -bin $bin -store $S -n $N -size 1024 -content rand -conc 1 -label lat-$a-r$rep -out $R $env; echo "rc lat-$a-r$rep $?" >> $OUT/lat-rc.txt
    rm -rf $S
  done
done
echo LAT-DONE
