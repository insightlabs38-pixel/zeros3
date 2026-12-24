#!/bin/bash
# hold.sh: the held-out runs of HOLDOUT.md, one at a time
export LAB_SWEEP=1 LIMIT=900; here=$(dirname $0)
i=0; for a in pin new new pin; do i=$((i+1))
$here/run.sh $a hold 3 3 12 0 A-$a-$i; $here/run.sh $a holdx 2 3 24 0 B-$a-$i; $here/run.sh $a holdx 2 99 16 0 C-$a-$i; echo "round $i $a done"; done
