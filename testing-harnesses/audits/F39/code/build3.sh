#!/bin/bash
# usage: build3.sh BIN fam pol arm   builds into /home/user/f39/stores/FAM.POL-ARM
bin=$1; fam=$2; pol=$3; arm=$4
d=/home/user/f39/stores/$fam.$pol-$arm; rm -rf $d; mkdir -p $d
F39_MANIFEST=/home/user/f39/data/$fam.tsv F39_KEEP=$d F39_POLICY=$pol $bin -test.run 'TestF39Build$' -test.v -test.timeout 3h > /home/user/f39/out/b2/build-$fam-$pol-$arm.txt 2>&1
echo "$fam $pol $arm exit=$? $(date -u +%T)"
