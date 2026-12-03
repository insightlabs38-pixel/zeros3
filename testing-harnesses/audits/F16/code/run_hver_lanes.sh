#!/bin/bash
# Record (not an acceptance criterion): the engine's own lanes on H-ver with F15's harness
# (testing-harnesses/audits/F15/code/zeros3_f15_lanes_test.go, unchanged): cdc and the DF25 def-archive
# (delta) lane. F15=<F15 code dir> ENG=<engine worktree at 89cf2f4> HOLD=<holdout dir> W=<work dir> Z=<engine binary>
set -e
D=$(cd $(dirname $0) && pwd)
F15=${F15:?}; ENG=${ENG:?}; HOLD=${HOLD:?}; W=${W:?}
mkdir -p $W/corpus $W/fx $W/raw $W/bin
{ head -1 $HOLD/manifest-holdout.tsv; grep '^H-ver' $HOLD/manifest-holdout.tsv; } > $W/corpus/manifest.tsv
ln -sfn $HOLD/H-ver $W/corpus/H-ver
cp $F15/zeros3_f15_lanes_test.go $ENG/
(cd $ENG && go test -c -tags 'f15bench df25bench b6bench b5locality b1rangeexperiment' -o $W/bin/p.test .)
rm -f $ENG/zeros3_f15_lanes_test.go
export ZEROS3_B6_FX=$W/fx ZEROS3_B6_CORPUS=$W/corpus ZEROS3_B6_FAMILIES=H-ver
$W/bin/p.test -test.run '^TestF15Build$' -test.count=1 >/dev/null
ZEROS3_B6_OUT=$W/raw/lanes.jsonl ZEROS3_B6_LANES=cdc,def-archive $W/bin/p.test -test.run '^TestF15Lanes$' -test.count=1 -test.timeout 0 >/dev/null
for l in cdc def-archive; do
  Z=${Z:?} bash $D/cold_rebalance.sh $W/fx/H-ver/$l $W/fx/cold-H-ver-$l >> $W/raw/lanes_cold.txt
done
echo done
