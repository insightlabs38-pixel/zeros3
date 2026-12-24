#!/bin/bash
# mix.sh OUT "ARMS" "MIXES" [LAB_X=..]: lifecycle runs, $J at a time (default 3; use J=1 for CPU figures); $SET is the corpus set
: ${S:?set S to a scratch directory}
o=$1 arms=$2 mixes=$3; shift 3; D=$S/c/${SET:-dev}
spec() { local r=""; for x in $(cat $(dirname $0)/mixes-${SET:-dev}.txt | awk -v m=$1 '$1==m{$1="";print}'); do r=$r,$D/$x; done; echo ${r#,}; }
for m in $mixes; do sp=$(spec $m); for a in $arms; do
 while [ $(jobs -rp | wc -l) -ge ${J:-3} ]; do wait -n; done
 ( f=$S/run-$m-$a-$RANDOM.txt; env "$@" LAB_ARM=$a LAB_MIX=$m LAB_DIRS=$sp LAB_OUT=$o timeout 540 $S/bin/lab-$a -test.timeout 9m -test.run 'Life$' > $f 2>&1 || { echo "$a $m FAILED"; tail -c 500 $f; }; grep -E "^(PASS|RECODE)" $f > $f.pass ) &
done; done; wait
