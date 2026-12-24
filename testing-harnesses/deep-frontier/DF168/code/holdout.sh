#!/bin/bash
# holdout.sh: the runs of HOLDOUT.md, one at a time
: ${S:?set S to a scratch directory}
export SET=hold J=1; cd $(dirname $0)
for m in ages entropy window pinned kept; do ./mix.sh $S/hold-h1.jsonl "base new new base" $m LAB_SEED=h1; done
for m in ages entropy; do ./mix.sh $S/hold-h2.jsonl "base new new base" $m LAB_SEED=h2; done
./mix.sh $S/hold-opt.jsonl "base new" ages LAB_SEED=h1 LAB_OPT=1
for m in ages entropy; do for a in base new; do ./mix.sh /dev/null $a $m LAB_SEED=h1 LAB_STORE=$S/kept-$m-$a; done; done
for m in ages entropy; do for a in base new new base; do LAB_MIX=$m LAB_ARM=$a LAB_STORE=$S/kept-$m-$a $S/bin/lab-new -test.run Ranges$ | grep ^READ; done; done > $S/hold-reads.txt
echo done > $S/hold.done
