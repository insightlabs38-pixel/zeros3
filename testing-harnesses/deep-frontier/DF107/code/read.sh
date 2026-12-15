#!/bin/bash
# read.sh STORE ARM NAME: copy $W/stores/STORE to scratch and run TestDF107Read with bin/ARM.test and the caller's
# DF107_* environment. FAM is the part of STORE before the first dot. Output: $W/raw/reads/NAME.txt
set -u
store=$1; arm=$2; name=$3
W=${W:-/home/user/df107}; DATA=${DATA:-/home/user/df107data}
fam=${store%%.*}
out=$W/raw/reads/$name.txt; mkdir -p $(dirname $out)
s=$W/scratch/read.$$; rm -rf $s; mkdir -p $s; cp -a $W/stores/$store $s/store
cd $W/wt-${arm:0:1}
{ echo "DF107RREAD store=$store arm=$arm bin=$(sha256sum $W/bin/$arm.test|cut -c1-12) env=$(env | grep -E '^DF107_' | tr '\n' ' ') start=$(date -u +%FT%TZ)"
  DF107_STORE=$s/store DF107_MANIFEST=$DATA/$fam.tsv GOMAXPROCS=${GOMAXPROCS:-4} \
  $W/bin/$arm.test -test.run '^TestDF107Read$' -test.v -test.timeout 4h 2>&1 | grep -E '^(DF107|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF107END $(date -u +%FT%TZ)"; } > $out 2>&1
rm -rf $s
