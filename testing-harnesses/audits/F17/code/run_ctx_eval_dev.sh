#!/bin/bash
cd /home/user/f17/bin
for spec in jsonA npmA binA "mixA=npmA+jsonA+binA"; do
  F17_CORPUS=/home/user/f17/corpus F17_MANIFEST=manifest-dev.tsv F17_DIR=/home/user/f17/ctx F17_MODE=eval F17_FAMILY="$spec" F17_TAGS=none,engine,cover,km16,milp,milp-M4,km8 \
  F17_OUT=/home/user/f17/raw/ctx-eval.jsonl ./f17ctx2.test -test.run TestF17Ctx -test.count=1 -test.timeout 0 2>&1 | tail -1
done
