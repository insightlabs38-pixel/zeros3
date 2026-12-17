#!/bin/bash
# D82-I2 A/B/A/A (N=20000 R=3 ./ab.sh): A = pin lab (base engine), B = candidate lab, from a scratch dir holding lab.base, lab.cand.
cd $(dirname $0); mkdir -p ab
N=${N:-20000}; FX=fx/auth$((N/1000))k
for r in $(seq 1 ${R:-3}); do for arm in A1:base B:cand A2:base A3:base; do
  tag=${arm%%:*}; bin=lab.${arm#*:}
  DF101_FIXTURE=$FX DF101_N=$N ./$bin -test.run '^TestDF101LabAuth$' -test.v -test.count=1 -test.timeout 2h 2>&1 | grep -E '^DF101' > ab/n$N-r$r-$tag.txt
done; done
echo DONE > ab/done-$N.txt
