#!/bin/bash
# mx.sh OUT "ARM:OPT .." "NAME=SPEC ..": mixed stores, J at a time
: ${S:?set S to a scratch directory}; cd $S
for m in $3; do n=${m%%=*}; sp=; IFS=+ read -ra fs <<<"${m#*=}"; for f in "${fs[@]}"; do sp="$sp${sp:+,}$S/c/${SET:-dev}/$f"; done
 for x in $2; do a=${x%:*} o=${x#*:}; while [ $(jobs -rp | wc -l) -ge ${J:-2} ]; do wait -n; done
 (rm -rf st/$n-m-$a$o; LAB_TIME=${T:-90} LAB_QUIET=${Q:-30} LAB_STORE=$S/st/$n-m-$a$o LAB_ARM=$a-o$o LAB_MIX=$n LAB_DIRS=$sp LAB_OPT=$o LAB_OUT=$S/$1 GOMAXPROCS=2 timeout 570 bin/lab-$a -test.timeout 9m -test.run 'DF168Life$' > log-$n-$a$o 2>&1 || { echo FAIL $n $x; tail -5 log-$n-$a$o; }) & done; done; wait
