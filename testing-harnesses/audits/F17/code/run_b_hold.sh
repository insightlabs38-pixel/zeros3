#!/bin/bash
# Track B holdout (frozen rules B-H1..B-H4 in HOLDOUT.md)
cd /home/user/f17/bin
H="F17L_CORPUS=/home/user/f17/holdout F17L_MANIFEST=manifest-holdout.tsv F17L_WORK=/home/user/f17/lifeh F17L_POLICY=all"
for pf in 0 1; do
  env $H F17L_OUT=/home/user/f17/raw/holdout/life.jsonl F17L_SCENARIO=units F17L_FAMILY=H17-ver F17L_KEYS=distinct F17L_DELETE=oldest F17L_PINFREE=$pf F17L_ORACLE=1 \
    ./f17life.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | python3 /home/user/f17/show_life.py
  env $H F17L_OUT=/home/user/f17/raw/holdout/life.jsonl F17L_SCENARIO=units F17L_FAMILY=H17-npm F17L_DELETE=alternate F17L_PINFREE=$pf \
    ./f17life.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | python3 /home/user/f17/show_life.py
  env $H F17L_OUT=/home/user/f17/raw/holdout/roll.jsonl F17L_SCENARIO=rolling F17L_FAMILY=H17-ver F17L_WINDOW=3 F17L_EVERY=1 F17L_PINFREE=$pf \
    ./f17life.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | grep -o '{.*"summary".*}\|FAIL.*\|panic.*'
done
