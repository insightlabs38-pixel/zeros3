#!/bin/bash
# lab.sh TAG POLICY STAGES fam... ; env passes through
TAG=$1; POL=$2; STG=$3; shift 3
cd /home/user/eng
for f in "$@"; do
  st=/home/user/w/st/$f.$TAG; rm -rf $st; mkdir -p $st
  o=/home/user/w/runs/dev/$f.$TAG.txt
  F29_KEEP=$st F29_MANIFEST=/home/user/w/fam/$f/manifest.tsv F29_STAGES=$STG F29_POLICY=$POL F29_KEEPLAST=${KEEPLAST:-2} F29_DELEVERY=${DELEVERY:-3} \
    python3 -I /home/user/f29audit/testing-harnesses/audits/F29/code/ru.py $o -- ${LAB:-/home/user/f29lab.test} -test.run '^TestF29Lab$' -test.timeout 0
  echo "$f $TAG $(grep -c '^PASS' $o) $(grep F25RU $o)" >> /home/user/w/runs/panel.log
done
