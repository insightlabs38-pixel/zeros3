#!/bin/bash
# cold.sh BIN STORE: every pack to the cold tier, recoded; bytes, CPU
S=$(dirname $(readlink -f $0)); b=$S/bin/zeros3-$1 d=$S/w/cold-$1-$3
rm -rf $d; cp -a $2 $d; $b tier init -store $d -tier cold > /dev/null 2>&1; $b tier move -store $d -from hot -to cold -all -apply > $S/out/cold-$1-$3.txt 2>&1
TIMEFORMAT="%U user %S sys %R s"; { time $b repack -store $d -tier cold -recompress -max-live-percent 100 -apply $4 >> $S/out/cold-$1-$3.txt 2>&1 ; } 2> $S/out/cold-time.txt; cat $S/out/cold-time.txt
