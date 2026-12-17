#!/bin/bash
R=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/ab2; mkdir -p $R; cd $R
for sp in holdout dev; do for P in trace; do for B in base cand; do
  L=$sp-$P-$B
  DF41_STORE=$R/st-$L DF41_TRACE=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus/trace-$sp.tsv DF41_CORPUS=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus/$sp DF41_PRUNE=$P DF41_LANE=$sp:$P:$B DF41_OUT=$R/ab.jsonl /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/df41-$B.test -test.run TestDF41Lane -test.count=1 -test.timeout 0 > log-$L 2>&1
  python3 -I /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/cold.py /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/z3 $R/st-$L $R/w-$L $R/drain.jsonl $L noopt
  rm -rf $R/w-$L $R/w-$L.hot
done; done; done
echo done
