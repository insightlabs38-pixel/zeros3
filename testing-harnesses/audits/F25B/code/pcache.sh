#!/bin/bash
# pcache.sh FAM: plan-only re-optimize of a kept rg store under plan-cache regimes; CPU per regime and cache bytes.
# Regimes: warm (cache as left by the panel), cold (cache removed, default budget), off (ZEROS3_PLAN_CACHE=off),
# b1 (cache removed, budget 1 MiB, then a second run on what that left).
set -euo pipefail
f=$1; src=/home/user/w/st/$f.rg; R=/home/user/w/runs/pc; E=/home/user/bin/zeros3-df58
OPT="authority optimize -archive -candidates 8 -max-depth 4"
run() { # regime dir env...
  local r=$1 d=$2; shift 2
  env "$@" python3 /home/user/f25b/code/ru.py $R/$f.$r.txt -- $E $OPT -store $d
  echo "F25BPC regime=$r cache_bytes=$(du -sb $d/plan-cache 2>/dev/null | cut -f1)" >> $R/$f.$r.txt
}
for r in warm cold off b1; do rm -rf pc/$f.$r; cp -a $src pc/$f.$r; done
run warm pc/$f.warm X=1
rm -rf pc/$f.cold/plan-cache; run cold pc/$f.cold X=1; run cold2 pc/$f.cold X=1
rm -rf pc/$f.off/plan-cache; run off pc/$f.off ZEROS3_PLAN_CACHE=off
rm -rf pc/$f.b1/plan-cache; run b1 pc/$f.b1 ZEROS3_PLAN_CACHE=1; run b1b pc/$f.b1 ZEROS3_PLAN_CACHE=1
