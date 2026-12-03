#!/bin/bash
# F16 frozen holdout runs (HOLDOUT.md): engine v1/bin with maintenance, production cold move, cold reads;
# OT-1 frozen configurations. B=<f16ot.test> Z=<engine binary> H=<holdout dir> H2=<holdout2 dir> W=<work dir>
B=${B:?}; Z=${Z:?}; H=${H:?}; H2=${H2:?}; W=${W:?}; mkdir -p $W/stores $W/raw
D=$(dirname $0)
cat > $W/matrix.txt <<'M'
lzrc-perobj-dict lzrc 1 65536 1
flate-perobj flate 1 65536 0
lzrc16k-dict lzrc 16384 65536 1
flate64k flate 65536 65536 0
lzrc64k-dict lzrc 65536 65536 1
M
for spec in "$H H-npm" "$H H-json" "$H H-ver" "$H2 H-json2"; do
  set -- $spec; C=$1; f=$2
  E=$B C=$C W=$W OUT=$W/raw/cost.jsonl FAMS=$f bash $D/run_engine_cost.sh
  for l in v1 bin; do
    Z=$Z bash $D/cold_rebalance.sh $W/stores/$f-$l $W/stores/cold-$f-$l >> $W/raw/engine_cold.txt
    F16_CORPUS=$C F16_FAMILY=$f F16_STORE=$W/stores/cold-$f-$l F16_OUT=$W/raw/engine_cold_read.jsonl F16_LANE=$l \
      F16_LABEL=cold $B -test.run 'TestF16Measure$' -test.count=1 -test.timeout=3h >/dev/null || echo "FAIL measure $f $l"
  done
  T=$B C=$C W=$W OUT=$W/raw/ot.jsonl FAMS=$f MATRIX=$W/matrix.txt bash $D/run_ot_matrix.sh
  rm -rf $W/stores/$f-v1 $W/stores/$f-bin $W/stores/cold-$f-v1 $W/stores/cold-$f-bin
done
echo done
