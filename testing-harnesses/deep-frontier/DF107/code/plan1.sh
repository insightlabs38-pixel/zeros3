#!/bin/bash
# plan1.sh: dev read matrix, arms interleaved A B L L B A per family (A: baseline engine on its store; B: candidate on
# its store; L: candidate engine on the baseline store = legacy recipes, reader-only changes)
cd /home/user/df107
export DF107_PASSES=cold,warm,fresh DF107_MAXOPS=48 DF107_SEED=10707
for fam in d-tgz d-zst d-pywheel d-wheel; do
  if [ $fam = d-wheel ]; then export DF107_CLASSES=r4k,r1m,near,whole,conc4 DF107_MAXSEC=30; else export DF107_CLASSES=r1,r4k,r64k,r1m,edge,rep,near,seq,whole,conc4 DF107_MAXSEC=30; fi
  r=0
  for arm in A B L L B A; do
    case $arm in A) st=$fam.a; bin=a;; B) st=$fam.b; bin=b;; L) st=$fam.a; bin=b;; esac
    n=$(ls raw/reads/$fam.$arm.r*.txt 2>/dev/null | wc -l); n=$((n+1))
    ./read.sh $st $bin $fam.$arm.r$n
    echo "$(date -u +%T) $fam $arm r$n done"
  done
done
