#!/bin/bash
# abloose.sh OUT [REPS]: interleaved base/cand/base(A-A) one-time loose migration under open-loop GETs (labB = base, labC = candidate).
S=${S:-/tmp/df105}  # scratch: lab builds (mklab.sh $S/labN) and fixtures; OUT=$1; : > $OUT
for rep in $(seq ${2:-4}); do for arm in base:labB cand:labC aa:labB; do
  (cd $S/${arm#*:} && DF101_FIXTURE=${FX:-$S/fx/auth20k} DF101_N=${N:-20000} DF105_RATE=${RATE:-2000} DF105_PASSES=${PASSES:-3} DF105_RUNNER=${RUNNER:-0} ./lab.test -test.run '^TestDF105LabLoose$' -test.count=1 -test.timeout 20m 2>&1 \
    | grep -E '^DF105(PASS|LOOSEFG|LAG|RPASS|RUNNER)' | sed "s/^\(DF105[A-Z]*\) /{\"arm\":\"${arm%%:*}\",\"rep\":$rep,\"tag\":\"\1\",\"r\":/; s/\$/}/" >> $OUT)
done; done
