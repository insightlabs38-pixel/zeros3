#!/bin/bash
# abc.sh OUTPREFIX CORPUS REPS fam...  arms: base (DF45 engine), m1 (candidate, F16_NOCARRY=1), cand; rotated order per rep
S=${S:?}
out=$1; corpus=$2; reps=$3; shift 3
arms=(base m1 cand)
for r in $(seq 1 $reps); do for f in "$@"; do
  for j in 0 1 2; do e=${arms[$(( (r+j) % 3 ))]}; rm -rf $S/st-ab
    bin=$S/cand.test; nc=; [ $e = base ] && bin=$S/base.test; [ $e = m1 ] && nc=1
    F16_NOCARRY=$nc F16_VERIFY=1 F16_CORPUS=$corpus F16_FAMILY=$f F16_STORE=$S/st-ab F16_OUT=$out-$e.jsonl F16_LANE=v1 F16_MAINT=1 F16_COLD=1 F16_LIFE=1 F16_TRACE=$out-$e-${f//[:\/]/_}-r$r.trace \
      $bin -test.run 'TestF16Cost$' -test.count=1 >/dev/null 2>>$out-$e.err || echo "FAIL $e $f"
  done; done; done
rm -rf $S/st-ab
