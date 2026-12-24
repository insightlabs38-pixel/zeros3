#!/bin/bash
# Layout: SCRATCH/{run.sh,build.sh}, SCRATCH/pin and SCRATCH/cand worktrees, SCRATCH/dev and SCRATCH/heldout from DF118 gen_hist.py.
# run.sh arm work backups prices  (one lab run; appends its JSON line)
S=$(dirname "$0"); arm=$1 work=$2 b=$3 pr=$4
bin=$S/lab.cand; [ $arm = pin ] && bin=$S/lab.pin
w=$work; [ -f $S/$work/ops.jsonl ] && w=$S/$work/ops.jsonl
o=$S/res/$arm-$work-$b-${pr:-fixed}
(cd $S/$([ $arm = pin ] && echo pin || echo cand) && DF166_ARM=$arm DF166_WORK=$w DF166_BACKUPS=$b DF166_PRICES=$pr $bin -test.run '^TestDF166Lab$' -test.v -test.timeout 280s) >$o.log 2>&1
grep '^DF166LAB' $o.log | sed 's/^DF166LAB //' >$o.json; [ -s $o.json ] || { echo "FAILED $o"; tail -5 $o.log; }
