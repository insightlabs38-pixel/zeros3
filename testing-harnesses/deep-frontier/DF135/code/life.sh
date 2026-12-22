#!/bin/bash
# life.sh CORPUS OUT ARM... : DF125 s3panel lifecycle (online maintenance), one arm at a time; the last store of an arm is kept
S=$(dirname $(readlink -f $0)); c=$1 o=$2; shift 2
for a in "$@"; do rm -rf $S/w/life-$a
 $S/bin/s3panel -lane life -sys zeros3 -bin $S/bin/zeros3-${a%%_*} -arm $a -online -clean=false $EXTRA -work $S/w/life-$a -out $o -corpus $c > $S/out/life-$a.txt 2>&1 || { echo "$a FAILED"; tail -c 600 $S/out/life-$a.txt; }
 echo "$a done $(date +%T)"; done
