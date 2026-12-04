#!/bin/bash
# Track C hysteresis lane: rolling W=4 eager on dev2 with the optimizer's incumbency knobs varied
cd /home/user/f17/bin
for fam in jq-roll vue-roll; do
  for knobs in "1e-9 1e-9" "0.01 default" "1 default" "0.1 1e-9"; do
    set -- $knobs
    env F17L_CORPUS=/home/user/f17/corpus2 F17L_MANIFEST=manifest-dev2.tsv F17L_WORK=/home/user/f17/lifehy F17L_OUT=/home/user/f17/raw/roll-hyst.jsonl \
      F17L_SCENARIO=rolling F17L_FAMILY=$fam F17L_WINDOW=4 F17L_EVERY=1 F17L_POLICY=all F17L_MIGW=$1 $( [ "$2" != default ] && echo F17L_MINGAIN=$2 ) \
      ./f17life3.test -test.run TestF17Life -test.count=1 -test.timeout 0 -test.v 2>&1 | grep -o '{.*"summary".*}\|FAIL.*\|panic.*'
  done
done
