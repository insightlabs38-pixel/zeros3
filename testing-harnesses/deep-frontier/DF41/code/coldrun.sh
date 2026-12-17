#!/bin/bash
R=/tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/cold; mkdir -p $R; cd $R
for sp in dev holdout; do for M in noopt full; do
  python3 -I /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/cold.py /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/z3 /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/run/whole/st-$sp-cdc $R/w-$sp-$M $R/cold.jsonl $sp $M
done
for T in hot cold; do
  if [ $T = hot ]; then C=$R/w-$sp-noopt.hot; O=$R/w-$sp-full.hot; else C=$R/w-$sp-noopt; O=$R/w-$sp-full; fi
  DF41_CDC_STORE=$C DF41_OPT_STORE=$O /tmp/claude-0/-home-user-zeros3/6518c530-5a51-5a69-aadf-22b2142fe388/scratchpad/bin/df41-cand.test -test.run TestDF41ColdAttr -test.count=1 2>&1 | grep '^DF41_COLD' | sed "s/^DF41_COLD /$sp $T /" >> $R/attr.txt
done; done
echo done
