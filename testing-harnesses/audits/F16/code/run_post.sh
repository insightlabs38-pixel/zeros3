#!/bin/bash
# F16 post-holdout runs (disclosed as such; none changes a frozen holdout result):
#  1. OT-1b direct records (value block 0) and the history archive (KEEPLOG=1) on dev, holdout and 200K synth;
#  2. SQLite control (code/sqlite_control.py) on the same inputs (TestF16Dump streams);
#  3. churn with the history archive kept.
# B=<test binary with tags f16ot,f16cost> D=<dev corpus> H=<holdout> H2=<holdout2> W=<work dir>
B=${B:?}; D=${D:?}; H=${H:?}; H2=${H2:?}; W=${W:?}; mkdir -p $W/stores $W/raw $W/dump
S=$(dirname $0)
cat > $W/m_direct.txt <<'M'
lzrc-direct-dict lzrc 0 65536 1
flate-direct flate 0 65536 0
M
cat > $W/m_log.txt <<'M'
lzrc-perobj-dict-log lzrc 1 65536 1
lzrc-direct-dict-log lzrc 0 65536 1
M
for spec in "$D jsonA" "$D npmA" "$H H-npm" "$H2 H-json2" "- synth:200000:1000:16"; do
  set -- $spec; C=$1; f=$2
  T=$B C=$C W=$W OUT=$W/raw/ot.jsonl FAMS=$f MATRIX=$W/m_direct.txt bash $S/run_ot_matrix.sh
  KEEPLOG=1 T=$B C=$C W=$W OUT=$W/raw/ot.jsonl FAMS=$f MATRIX=$W/m_log.txt bash $S/run_ot_matrix.sh
  F16_CORPUS=$C F16_FAMILY=$f F16_DUMP=$W/dump/obj.stream $B -test.run 'TestF16Dump$' -test.count=1 >/dev/null || echo "FAIL dump $f"
  python3 -I $S/sqlite_control.py $W/dump/obj.stream $f $W/stores/sqlite $W/raw/sqlite.jsonl deflate >/dev/null || echo "FAIL sqlite $f"
  rm -rf $W/stores/sqlite $W/dump/obj.stream
done
for w in 1 16; do
  F16_SYS=ot F16_STORE=$W/stores/churn-ot F16_OUT=$W/raw/churn.jsonl F16_N=20000 F16_WRITERS=$w F16_OT_VBLOCK=16384 F16_OT_KEEPLOG=1 \
    $B -test.run 'TestF16Churn$' -test.count=1 -test.timeout=2h >/dev/null || echo "FAIL churn keeplog $w"
  rm -rf $W/stores/churn-ot
done
F16_SYS=ot F16_STORE=$W/stores/churn-ot F16_OUT=$W/raw/churn.jsonl F16_N=20000 F16_WRITERS=1 F16_OT_CODEC=lzrc F16_OT_VBLOCK=0 F16_OT_DICT=1 F16_OT_KEEPLOG=1 \
  $B -test.run 'TestF16Churn$' -test.count=1 -test.timeout=2h >/dev/null || echo "FAIL churn direct"
rm -rf $W/stores/churn-ot
echo done
