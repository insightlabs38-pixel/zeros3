#!/bin/bash
# bld.sh RUN BIN SET FAMILY [env]: one collection stored over S3 with online maintenance into runs/RUN/BIN-FAMILY. One at a time: fixed port.
S=$(dirname $(readlink -f $0)); r=$1 b=$2 set=$3 f=$4; shift 4; w=$S/runs/$r/$b-$f
[ -e $w ] && { echo "$w exists"; exit 1; }; mkdir -p $w
env "$@" flock $S/panel.lock $S/bin/s3panel -lane import -online -sys zeros3 -bin $S/bin/zeros3-$b -arm $b -clean=false -work $w -out $w/out.jsonl -corpus $S/c/$set -only $f > $w/log.txt 2>&1 || { echo "$b $f FAILED"; tail -c 700 $w/log.txt; }
echo "$f $(python3 $S/sumcoll.py $w/out.jsonl)"
