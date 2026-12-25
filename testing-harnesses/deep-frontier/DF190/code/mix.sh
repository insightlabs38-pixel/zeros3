#!/bin/bash
# mix.sh OUT "ARMS" "MIXES" [LAB_X=..]: DF168's lab runs, $J side by side (default 3; J=1 for CPU figures); arm NAME+w or NAME+h runs lab-NAME with LAB_WIRE=1 or h; $SET is the corpus set
: ${S:?set S to a scratch directory}
o=$1 arms=$2 mixes=$3; shift 3; D=$S/c/${SET:-dev}; h=$(cd $(dirname $0) && pwd)
for m in $mixes; do sp=$(awk -v m=$m -v D=$D '$1==m{for(i=2;i<=NF;i++)printf "%s%s/%s",(i>2?",":""),D,$i}' $h/mixes.txt); for a in $arms; do
 while [ $(jobs -rp | wc -l) -ge ${J:-3} ]; do wait -n; done
 w=; case $a in *+w) w=1;; *+h) w=h;; esac
 ( f=$S/run-$m-$a-$RANDOM.txt; env "$@" LAB_WIRE=$w LAB_ARM=$a LAB_MIX=$m LAB_DIRS=$sp LAB_OUT=$o timeout 540 $S/bin/lab-${a%+*} -test.timeout 9m -test.run 'Life$' > $f 2>&1 || { echo "$a $m FAILED"; tail -c 500 $f; } ) &
done; done; wait
