#!/bin/bash
# reps.sh SET FAMILY N ARM..: interleaved repeats; early = maintenance passes that rewrote packs before the plan was applied
S=$(dirname $(readlink -f $0)); s=$1 f=$2 n=$3; shift 3
for r in $(seq $n); do for v in "$@"; do CS=$s $S/coll.sh $v rep-$f $f > /dev/null
 python3 - $S/w/coll/server.log $v $r $S/st/$v-$f >> $S/out/rep-$f.txt <<'P'
import sys,re,json
e=0
for l in open(sys.argv[1]):
    if 'optimize slice' in l and '"applied":0' not in l: break
    if 'maintenance pass' in l: e+=1
print(sys.argv[2],sys.argv[3],"early",e)
P
done; done; echo repdone >> $S/out/rep-$f.txt
