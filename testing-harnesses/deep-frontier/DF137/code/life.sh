#!/bin/bash
# life.sh RUN BIN CORPUS [env]: retained-collection lifecycle into runs/RUN/BIN-CORPUS; one at a time (fixed port)
S=$(dirname $(readlink -f $0)); w=$S/runs/$1/$2-$3; [ -e $w ] && { echo exists; exit 1; }; mkdir -p $w; c=$3 b=$2; shift 3
env "$@" flock $S/panel.lock $S/bin/colpanel -lane col -online -sys zeros3 -bin $S/bin/zeros3-$b -arm $b -clean=false -work $w -out $w/out.jsonl -corpus $S/c/$c > $w/log.txt 2>&1 || { echo FAILED; tail -c 500 $w/log.txt; }
python3 $S/sumcol.py $w/out.jsonl
