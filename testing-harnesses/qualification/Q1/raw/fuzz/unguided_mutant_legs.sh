#!/bin/bash
F=/tmp/claude-0/s/109497720961/scratchpad/q1/fuzz; O=$F/run2
source <(sed -n '/^leg()/,/^}/p' $F/run2.sh)
for r in 1 2; do leg fixedmutant-oldseeds fmut-old $r; leg fixedmutant-newseeds fmut-new $r; done
echo ALLDONE2 >> $O/table.tsv
