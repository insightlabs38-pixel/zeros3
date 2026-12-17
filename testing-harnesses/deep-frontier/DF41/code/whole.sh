#!/bin/bash
cd /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/whole
for sp in dev holdout; do for L in cdc epoch; do
  env F19_TRACE=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus/trace-$sp.tsv F19_CORPUS=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/corpus F19_SPLIT=$sp F19_STORE=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/whole/st-$sp-$L F19_LANE=$sp:$L F19_ACTION=$L F19_OUT=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/whole/trace.jsonl GOGC=25 /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/f19.test -test.run '^TestF19Trace$' -test.count=1 -test.timeout 0 > log-$sp-$L 2>&1
done
for st in cdc epoch; do DF41_STORE=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/whole/st-$sp-$st /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/df41.test -test.run TestDF41Diag -test.v 2>&1 | grep -E 'current:|planned|fromCDC|^cdc:' > diag-$sp-$st; done
rm -rf g1; cp -a st-$sp-epoch g1; /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/z3 gc -store g1 -apply >/dev/null 2>&1; DF41_STORE=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/whole/g1 /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/df41.test -test.run TestDF41Diag -test.v 2>&1 | grep -E 'current:|planned|fromCDC|^cdc:' > diag-$sp-epochgc
done
echo done
