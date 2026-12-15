#!/bin/bash
# usage: build.sh BIN fam pol...  builds stores serially into /home/user/f39/stores/FAM.POL
bin=$1; fam=$2; shift 2
for pol in "$@"; do
  d=/home/user/f39/stores/$fam.$pol; rm -rf $d; mkdir -p $d
  F39_MANIFEST=/home/user/f39/data/$fam.tsv F39_KEEP=$d F39_POLICY=$pol $bin -test.run 'TestF39Build$' -test.v -test.timeout 3h > /home/user/f39/out/b2/build-$fam-$pol.txt 2>&1
  echo "$fam $pol exit=$? $(date -u +%T)"
done
