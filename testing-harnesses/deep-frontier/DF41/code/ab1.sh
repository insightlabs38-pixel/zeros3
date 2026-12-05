#!/bin/bash
R=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/ab1; mkdir -p $R; cd $R
for sp in dev holdout; do for P in trace native; do for B in base cand; do
  DF41_STORE=$R/st DF41_TRACE=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus/trace-$sp.tsv DF41_CORPUS=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus/$sp DF41_PRUNE=$P DF41_LANE=$sp:$P:$B DF41_OUT=$R/ab.jsonl /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/df41-$B.test -test.run TestDF41Lane -test.count=1 -test.timeout 0 > log-$sp-$P-$B 2>&1
  /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/z3 verify -store $R/st -deep 2>&1 | tail -1 > verify-$sp-$P-$B
  DF41_STORE=$R/st /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/df41-cand.test -test.run TestDF41Diag -test.v 2>&1 | grep -E '^(current|planned|fromCDC):' | sed 's/ sel=.*//' > diag-$sp-$P-$B
  F19_TRACE=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus/trace-$sp.tsv F19_READ_STORE=$R/st F19_OUT=$R/read.jsonl F19_LABEL=$sp:$P:$B F19_CORPUS=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus F19_SPLIT=$sp /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/f19.test -test.run '^TestF19Read$' -test.count=1 > readlog-$sp-$P-$B 2>&1
done; done; done
rm -rf $R/st; echo done
