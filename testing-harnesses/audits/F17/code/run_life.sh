#!/bin/bash
# usage: run_life.sh units FAMILY POLICY... | series FAMILY KEEP EVERY POLICY
cd /home/user/f17/bin; export F17L_KEYS F17L_DELETE
export F17L_CORPUS=/home/user/f17/corpus F17L_WORK=/home/user/f17/life F17L_OUT=/home/user/f17/raw/life.jsonl
mkdir -p $F17L_WORK
sc=$1; fam=$2; shift 2
if [ "$sc" = units ]; then
  for pol in "$@"; do
    F17L_SCENARIO=units F17L_FAMILY=$fam F17L_POLICY=$pol ./f17life.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | grep -v '^=== RUN' | tail -8
    rm -rf $F17L_WORK/$fam-$pol $F17L_WORK/$fam-$pol-fresh
  done
else
  F17L_SCENARIO=series F17L_FAMILY=$fam F17L_KEEP=$1 F17L_EVERY=$2 F17L_POLICY=$3 ./f17life.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | grep -v '^=== RUN' | tail -4
fi
