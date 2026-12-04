#!/bin/bash
# plans (ctx harness mode plan) then the real cold lanes, dev families then holdout H17-npm
cd /home/user/f17/bin
plan() { # ctxdir corpus manifest spec tags
  F17_CORPUS=$2 F17_MANIFEST=$3 F17_DIR=$1 F17_MODE=plan F17_FAMILY="$4" F17_TAGS=$5 ./f17ctx3.test -test.run TestF17Ctx -test.count=1 -test.timeout 0 2>&1 | tail -1
}
for spec in jsonA binA "mixA=npmA+jsonA+binA"; do
  plan /home/user/f17/ctx /home/user/f17/corpus manifest-dev.tsv "$spec" none,engine,cover,km16,milp,milp-M4
  /home/user/f17/run_cold_md.sh "$spec" /home/user/f17/corpus manifest-dev.tsv /home/user/f17/ctx none engine cover km16 milp milp-M4
done
plan /home/user/f17/ctx /home/user/f17/corpus manifest-dev.tsv npmA milp-M4
/home/user/f17/run_cold_md.sh npmA /home/user/f17/corpus manifest-dev.tsv /home/user/f17/ctx milp-M4
plan /home/user/f17/ctxh /home/user/f17/holdout manifest-holdout.tsv H17-npm none,engine,cover,km16,milp,milp-M4
/home/user/f17/run_cold_md.sh H17-npm /home/user/f17/holdout manifest-holdout.tsv /home/user/f17/ctxh none engine cover km16 milp milp-M4
