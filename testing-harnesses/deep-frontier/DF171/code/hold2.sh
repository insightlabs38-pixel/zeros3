#!/bin/bash
# hold2.sh: the runs of the second plan, one at a time
export LAB_SWEEP=1 LIMIT=900; here=$(dirname $0)
i=0; for a in pin new2 new2 pin; do i=$((i+1))
$here/run.sh $a conf 3 3 12 0 D-$a-$i; $here/run.sh $a confx 2 3 16 0 E-$a-$i; echo "round $i $a done"; done
