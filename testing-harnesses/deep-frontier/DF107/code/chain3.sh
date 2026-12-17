#!/bin/bash
# chain3.sh: dev B stores rebuilt with the final candidate (b2) for selection/bytes comparison; d-pywheel
# nested-base arms (A vs C = final candidate on its b2 store, interleaved A C C A); then the held-out plan.
cd /home/user/df107
for f in d-tgz d-zst d-pywheel d-wheel; do ./build.sh $f strong ogk b2 > /dev/null
  printf "%s b=%s b2=%s\n" $f $(du -sB1 --exclude=plan-cache stores/$f.b | cut -f1) $(du -sB1 --exclude=plan-cache stores/$f.b2 | cut -f1); done
export DF107_PASSES=cold,warm,fresh DF107_MAXOPS=48 DF107_SEED=10707 DF107_CLASSES=r4k,r1m,seq,whole,conc4 DF107_MAXSEC=30
for arm in A C C A; do case $arm in A) st=d-pywheel.a; bin=a;; C) st=d-pywheel.b2; bin=b;; esac
  n=$(ls raw/reads/d-pywheel.$arm.r*.txt 2>/dev/null | wc -l); ./read.sh $st $bin d-pywheel.$arm.r$((n+1)); echo "$(date -u +%T) $arm done"; done
unset DF107_CLASSES
./plan2.sh
