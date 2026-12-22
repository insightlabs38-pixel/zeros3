#!/bin/bash
# life.sh BIN ARM CORPUS OUT.jsonl [s3panel flags]: one lifecycle run (DF125 s3panel, online maintenance)
b=$1 a=$2 c=$3 o=$4; shift 4
$S/bin/s3panel -lane life -sys zeros3 -bin $S/bin/zeros3-$b -arm $a -online -work ${W:-$S/w/life} -out $o -corpus $c "$@" > $S/out/life-$a.txt 2>&1 || { echo "$a FAILED"; tail -c 600 $S/out/life-$a.txt; }
