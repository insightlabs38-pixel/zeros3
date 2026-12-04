#!/bin/bash
# usage: run_units_pf.sh FAMILY DELETE [CORPUS MANIFEST]   base and research start, distinct keys
cd /home/user/f17/bin
for pf in 0 1; do
  F17L_CORPUS=${3:-/home/user/f17/corpus} F17L_MANIFEST=${4:-manifest-dev.tsv} F17L_WORK=/home/user/f17/life F17L_OUT=/home/user/f17/raw/life.jsonl \
  F17L_SCENARIO=units F17L_FAMILY=$1 F17L_KEYS=distinct F17L_DELETE=$2 F17L_POLICY=all F17L_PINFREE=$pf F17L_ORACLE=1 \
  ./f17life.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | python3 /home/user/f17/show_life.py
done
