#!/bin/bash
# Each leg runs in its own empty cwd (no testdata corpus is read, crashers stay there) with its own fuzz cache.
F=/tmp/claude-0/s/109497720961/scratchpad/q1/fuzz; O=$F/run2
leg() { # name binary rep
  d=$O/$1-$3; rm -rf $d; mkdir -p $d; cd $d
  s=$(date +%s.%N); $F/$2.test -test.run '^$' -test.fuzz '^FuzzXDeltaEnvelope$' -test.fuzztime 45s -test.fuzzminimizetime 1x \
    -test.fuzzcachedir $d/cache -test.parallel 4 > $d/log 2>&1; rc=$?
  e=$(python3 -c "print(round($(date +%s.%N)-$s,1))")
  ex=$(grep -o 'execs: [0-9]*' $d/log | tail -1); why=$(grep -m1 -o 'zeros3_[a-z_0-9]*\.go:[0-9]*: .*\|panic: .*' $d/log)
  echo -e "$1\trep$3\trc=$rc\t${e}s\t${ex:-execs: n/a}\t${why:-none}\tcrashers=$(ls $d/testdata/fuzz/FuzzXDeltaEnvelope 2>/dev/null | wc -l)" >> $O/table.tsv
}
: > $O/table.tsv
for r in 1 2 3; do leg prefix-oldseeds base-old $r; leg prefix-newseeds base-new $r; done
for r in 1 2; do leg mutant-oldseeds mut-old $r; leg mutant-newseeds mut-new $r; done
leg fixed-oldseeds fixed-old 1; leg fixed-newseeds fixed-new 1
echo ALLDONE >> $O/table.tsv
