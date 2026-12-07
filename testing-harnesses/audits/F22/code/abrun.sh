#!/bin/bash
# Matched A/B/C comparison of P1 (HOLDOUT.md arms). usage: abrun.sh NAME FILELIST|synthetic OUTDIR [reps]
# A = DF48, B = DF48+P1 (presize on), C = B with ZEROS3_SEG_PRESIZE=off. Rotated interleaving.
set -u
NAME=$1; SRC=$2; OUT=$3; REPS=${4:-3}; IOB=/home/user/bin/iobench; W=/home/user/runs/ab-$NAME
mkdir -p "$OUT"; rm -rf "$W"; mkdir -p "$W"; R=$OUT/ab-$NAME.jsonl
arm() { # arm rep conc
  local a=$1 rep=$2 conc=$3 bin env=""
  case $a in A) bin=/home/user/bin/zeros3-df48;; B) bin=/home/user/bin/zeros3-f22p;; C) bin=/home/user/bin/zeros3-f22p; env="-env ZEROS3_SEG_PRESIZE=off";; esac
  local S=$W/s-$a-$rep-c$conc L=$NAME-$a-r$rep-c$conc
  if [ "$SRC" = synthetic ]; then
    $IOB put -bin $bin -store $S -n 2000 -size 1024 -content rand -conc $conc -label $L -out $R -manifest $W/m-$L.json $env
  else
    $IOB put -bin $bin -store $S -content files -files $SRC -conc $conc -label $L -out $R -manifest $W/m-$L.json $env
  fi
  echo "rc $L put=$?" >> $OUT/ab-$NAME-rc.txt
  $IOB get -bin $bin -store $S -manifest $W/m-$L.json -conc 8 -mode whole -label $L-get -out $R $env
  echo "rc $L get=$?" >> $OUT/ab-$NAME-rc.txt
  # store composition after the clean close (apparent bytes per top-level directory)
  find "$S" -type f -printf '%s %P\n' | awk -v l=$L '{split($2,p,"/"); d=(p[2]==""?"root":p[1]); b[d]+=$1} END{for(k in b) printf "%s\t%s\t%d\n", l, k, b[k]}' >> $OUT/ab-$NAME-sizes.tsv
  # a harness that dies mid-lane can leave an engine behind (F22-012): stop and record it
  if pgrep -f "store $S " >/dev/null; then echo "STRAY $L" >> $OUT/ab-$NAME-rc.txt; pkill -TERM -f "store $S "; sleep 2; pkill -KILL -f "store $S "; fi
  rm -rf $S
}
orders=("A B C" "B C A" "C A B")
for rep in $(seq 1 $REPS); do
  for conc in 1 16; do
    for a in ${orders[$(( (rep-1) % 3 ))]}; do arm $a $rep $conc; done
  done
done
echo AB-DONE $NAME
