#!/bin/bash
# build.sh BIN TAG fam pol... : builds stores serially into $S/stores/TAG/FAM.POL
S=/tmp/claude-0/s/221257025015/scratchpad/f114
bin=$1; tag=$2; fam=$3; shift 3
for pol in "$@"; do
  d=$S/stores/$tag/$fam.$pol; rm -rf $d; mkdir -p $d $S/out/$tag
  F39_MANIFEST=$S/data/$fam.tsv F39_KEEP=$d F39_POLICY=$pol $bin -test.run 'TestF39Build$' -test.v -test.timeout 3h > $S/out/$tag/build-$fam-$pol.txt 2>&1
  echo "$fam $pol exit=$? $(date -u +%T)"
done
