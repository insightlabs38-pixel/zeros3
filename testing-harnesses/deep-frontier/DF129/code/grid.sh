#!/bin/bash
# grid.sh BIN ARM OUT "scen:keep ..." "fam ..." : lab runs, four at a time (bytes and plans do not depend on timing; CPU here is
# only indicative). DIRS and POL come from the environment.
B=$1 A=$2 O=$3; mkdir -p $O; S=${SCRATCH:?}
for s in $4; do for f in $5; do echo "$s $f"; done; done | xargs -P ${P:-4} -L1 bash -c '
 k=${0#*:}; sc=${0%:*}; o='$O'/'$A'-$sc$k-$1.jsonl; rm -f $o; d=$(mktemp -d '$S'/w/g.XXXX)
 TMPDIR=$d DF129_SCEN=$sc DF129_KEEP=$k DF129_FAMS=$1 DF129_ARM='$A' DF129_OUT=$o '$B' -test.run TestDF129Life$ -test.timeout 20m > $o.log 2>&1 || { echo "FAIL $o"; tail -5 $o.log; }; rm -rf $d'
