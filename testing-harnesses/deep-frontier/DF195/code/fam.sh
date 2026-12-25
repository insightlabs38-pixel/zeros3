#!/bin/bash
# r.sh OUT "ARM:OPT ..." "FAM:RULE:EVERY ..." : lifecycle of each family alone, 4 side by side, stores kept in st/
: ${S:?set S to a scratch directory}; cd $S; mkdir -p st
for m in $3; do IFS=: read f ru ev <<<"$m"; for x in $2; do a=${x%:*} o=${x#*:}
 while [ $(jobs -rp | wc -l) -ge ${J:-4} ]; do wait -n; done
 (rm -rf st/$f-$ru-$a$o; LAB_TIME=${T:-70} LAB_QUIET=${Q:-30} LAB_STORE=$S/st/$f-$ru-$a$o LAB_ARM=$a-o$o LAB_MIX=$f-$ru LAB_DIRS=$S/c/${SET:-dev}/$f:$ru:$ev LAB_OPT=$o LAB_OUT=$S/$1 GOMAXPROCS=1 timeout 500 bin/lab-$a -test.timeout 9m -test.run 'DF168Life$' > log-$f-$ru-$a$o 2>&1 || { echo FAIL $m $x; tail -5 log-$f-$ru-$a$o; }) & done; done; wait
