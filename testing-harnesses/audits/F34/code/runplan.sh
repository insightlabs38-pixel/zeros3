#!/bin/bash
# runplan.sh PLAN: scored read runs, serial, one line per run: OUTNAME STORE BINNAME MAXSEC [ENV=VAL ...]
# Fixed frozen parameters: F34_MAXOPS=48 F34_SEED=3434 F34_DROP=1 F34_PASSES=cold,warm,fresh, GOMAXPROCS=4.
# Waits while any build (TestF34Lab) or go compile is running, so scored reads never overlap them.
plan=$1; log=/home/user/f34/stage/raw/reads/plan.$(basename $plan).log
while read -r out store bin maxsec envs; do
  [ -z "$out" ] && continue; case $out in \#*) continue;; esac
  [ -s /home/user/f34/stage/raw/reads/$out.txt ] && grep -q '^PASS' /home/user/f34/stage/raw/reads/$out.txt && continue
  while pgrep -f 'TestF34Lab|go-build|/compile ' > /dev/null; do sleep 5; done
  echo "$(date -u +%T) $out $store $bin $maxsec $envs" >> $log
  env -i PATH=$PATH HOME=$HOME GOMAXPROCS=4 F34_MAXOPS=48 F34_MAXSEC=$maxsec F34_SEED=3434 F34_DROP=1 F34_PASSES=cold,warm,fresh \
    F34_CLASSES=r1,r4k,r4ka,r64k,r1m,rep,near,whole,conc4 $envs BIN=/home/user/f34/bin/f34lab.$bin.test \
    /home/user/f34/stage/code/read1.sh $store $out $out
done < $plan
echo "$(date -u +%T) done" >> $log
