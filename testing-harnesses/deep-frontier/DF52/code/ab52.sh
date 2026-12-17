#!/bin/bash
# ab52.sh OUTPREFIX CORPUS REPS fam1 fam2 ...   (base/cand alternating, order flipped each rep)
# Needs $S/base.test and $S/cand.test (F16 cost harness, DF47 copy, built in each tree with -tags f16cost).
S=${S:?scratch dir}
out=$1; corpus=$2; reps=$3; shift 3
for r in $(seq 1 $reps); do for f in "$@"; do
  order="base cand"; [ $((r%2)) -eq 0 ] && order="cand base"
  for e in $order; do rm -rf $S/st-ab
    F16_VERIFY=1 F16_CORPUS=$corpus F16_FAMILY=$f F16_STORE=$S/st-ab F16_OUT=$out-$e.jsonl F16_LANE=v1 F16_MAINT=1 F16_COLD=${F16_COLD:-1} \
      $S/$e.test -test.run 'TestF16Cost$' -test.count=1 -test.timeout 0 >/dev/null 2>$out-$e.err || echo "FAIL $e $f rep $r"
  done; done; done
rm -rf $S/st-ab
