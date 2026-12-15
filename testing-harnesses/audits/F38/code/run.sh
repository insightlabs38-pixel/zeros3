#!/bin/bash
# usage: run.sh OUTDIR POLICY STAGES fam...
source /home/user/f38/env.sh
out=$1; pol=$2; stg=$3; shift 3
mkdir -p $out
cd /home/user/f38/data
for f in "$@"; do
  F38_MANIFEST=/home/user/f38/data/$f.tsv F38_STAGES=$stg F38_POLICY=$pol F38_CHECK=1 \
    /home/user/f38/bin/f38lab.pin.test -test.run '^TestF38Lab$' -test.v -test.timeout 3h -test.count=1 > $out/$f.$pol.txt 2>&1
  echo "$f $pol rc=$? $(date -u +%H:%M:%S)" >> $out/done.log
done
