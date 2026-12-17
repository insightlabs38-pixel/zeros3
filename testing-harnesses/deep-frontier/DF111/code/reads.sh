#!/bin/bash
# reads.sh FAM ARM_STORE BIN ROUND: time read classes (cold with page cache dropped, warm) on stores/FAM.ARM_STORE (K state).
set -u
W=${W:-/tmp/df111}; fam=$1; st=$2; bin=$3; round=$4
out=$W/raw/reads/$fam.$st.r$round.txt; mkdir -p $(dirname $out)
cd $W/wt-b
DF111_DROP=1 DF111_STORE=$W/stores/$fam.$st DF111_MANIFEST=$W/data/$fam.tsv DF111_CLASSES=${CLASSES:-r4k,r64k,edge,near,whole} DF111_MAXOPS=${MAXOPS:-48} \
  $W/bin-$bin.test -test.run '^TestDF111Read$' -test.v -test.timeout 2h 2>&1 | grep -E '^(DF111|---|FAIL|panic)' > $out
grep -E 'DF111READ|FAIL|panic' $out | cut -f1-8,10
