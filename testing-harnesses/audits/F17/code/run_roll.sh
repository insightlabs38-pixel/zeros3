#!/bin/bash
# usage: run_roll.sh FAMILY WINDOW EVERY   (base, then the research pin-free start)
cd /home/user/f17/bin
for pf in 0 1; do
  F17L_CORPUS=/home/user/f17/corpus2 F17L_MANIFEST=manifest-dev2.tsv F17L_WORK=/home/user/f17/life F17L_OUT=/home/user/f17/raw/roll.jsonl \
  F17L_SCENARIO=rolling F17L_FAMILY=$1 F17L_WINDOW=$2 F17L_EVERY=$3 F17L_POLICY=all F17L_PINFREE=$pf \
  ./f17life.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | grep -o '{.*"summary".*}\|FAIL.*\|panic.*'
done
