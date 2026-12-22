#!/bin/bash
# impused.sh BUNDLE ROUNDS NAME=BIN...: import into a copy of a store already at the segment level, arms interleaved; wall ms and CPU ms
: "${S:?scratch directory}"; B=$1 N=$2; shift 2; T=$S/w/used-tmpl; rm -rf "${T:?}"
first=${1#*=}; $first serve -store $T -addr 127.0.0.1:19951 -access-key k -secret-key kkkkkkkk > /dev/null 2>&1 & p=$!; sleep 1
PORT=19951 python3 -c "
import sys,os; sys.argv=['x','none']; exec(open('$(dirname $0)/impbench.py').read().split('if sys.argv[1] ==')[0]); assert req('PUT','/x')[0]==200 and req('PUT','/x/y')[0]==200"
kill $p; wait $p
for r in $(seq $N); do for a in "$@"; do D=$S/w/used; rm -rf "${D:?}"; cp -a $T $D; sync
 TIMEFORMAT='%R %U %S'; t=$( { time ${a#*=} bundle import -store $D -in $B > /dev/null; } 2>&1 ); echo "${a%%=*} $t"; rm -rf "${D:?}"; done; done |
 awk '{w[$1]=w[$1]" "$2*1000; c[$1]=c[$1]" "($3+$4)*1000} END{for(a in w){print a, "wall ms", w[a], "| cpu ms", c[a]}}'
