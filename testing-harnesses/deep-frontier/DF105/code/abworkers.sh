#!/bin/bash
# abworkers.sh OUT [REPS]: one migrating pass (pass 0 of the DF101 auth fixture) under open-loop GETs at maintenance
# fan-out 4 (GOMAXPROCS, the in-process default), 2 (serve's -maintenance-workers default) and 1, interleaved (labC).
S=${S:-/tmp/df105}  # scratch: lab builds (mklab.sh $S/labN) and fixtures; OUT=$1; : > $OUT
for rep in $(seq ${2:-3}); do for w in 4 2 1; do
  (cd $S/labC && ZEROS3_MAINT_WORKERS=$w DF101_FIXTURE=${FX:-$S/fx/auth20k} DF101_N=20000 DF105_RATE=${RATE:-2000} DF105_PASSES=1 ./lab.test -test.run '^TestDF105LabLoose$' -test.count=1 -test.timeout 20m 2>&1 \
    | grep -E '^DF105(PASS|LOOSEFG|LAG)' | sed "s/^\(DF105[A-Z]*\) /{\"arm\":\"w$w\",\"rep\":$rep,\"tag\":\"\1\",\"r\":/; s/\$/}/" >> $OUT)
done; done
