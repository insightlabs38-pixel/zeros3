#!/bin/bash
# read.sh STORE ARM NAME: copy $W/stores/STORE to scratch and run TestDF109Read with bin/ARM.test and the caller's
# DF109_* environment. FAM is the part of STORE before the first dot. Output: $W/raw/reads/NAME.txt
set -u
store=$1; arm=$2; name=$3
W=${W:-/tmp/df109}
fam=${store%%.*}
out=$W/raw/reads/$name.txt; mkdir -p $(dirname $out)
s=$W/scratch/read.$$; rm -rf $s; mkdir -p $s; cp -a $W/stores/$store $s/store
cd $W/wt-${arm:0:1}
{ echo "DF109RREAD store=$store arm=$arm bin=$(sha256sum $W/bin/$arm.test|cut -c1-12) env=$(env | grep -E '^DF109_' | tr '\n' ' ') start=$(date -u +%FT%TZ)"
  DF109_STORE=$s/store DF109_MANIFEST=$W/data/$fam.tsv GOMAXPROCS=${GOMAXPROCS:-4} \
  $W/bin/$arm.test -test.run '^TestDF109Read$' -test.v -test.timeout 4h 2>&1 | grep -E '^(DF109|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF109END $(date -u +%FT%TZ)"; } > $out 2>&1
rm -rf $s
