#!/bin/bash
# read1.sh STORE ARM OUTNAME: copy /home/user/f34/stores/STORE to scratch and run TestF34Read on it with the caller's
# environment (ZEROS3_* switches, F34_CLASSES, F34_MAXOPS, F34_DROP, ...). FAM is the part of STORE before the first dot.
set -u
store=$1; arm=$2; name=$3
BIN=${BIN:-/home/user/f34/bin/f34lab.pin.test}; DATA=${DATA:-/home/user/f34/data}
fam=${store%%.*}
out=/home/user/f34/stage/raw/reads/$name.txt; mkdir -p $(dirname $out)
w=/home/user/f34/scratch/read.$$; rm -rf $w; mkdir -p $w; cp -a /home/user/f34/stores/$store $w/store
cd /home/user/f34/lab
{ echo "F34RREAD store=$store arm=$arm bin=$(sha256sum $BIN|cut -c1-12) env=$(env | grep -E '^(ZEROS3_|F34_)' | tr '\n' ' ') start=$(date -u +%FT%TZ)"
  F34_STORE=$w/store F34_MANIFEST=$DATA/$fam.tsv ZEROS3_CHUNK_CACHE_MIB=${CACHE:-32} \
  /home/user/f34/bin/ptime $BIN -test.run '^TestF34Read$' -test.v -test.timeout 4h 2>&1 | grep -E '^(F34|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "F34END $(date -u +%FT%TZ)"; } > $out 2>&1
rm -rf $w
