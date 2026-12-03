#!/bin/bash
# F16 engine cost runs: E=<f16cost/f16ot test binary> C=<corpus> W=<work> OUT=<jsonl>; FAMS, LANES, MAINT.
E=${E:?}; C=${C:?}; W=${W:?}; OUT=${OUT:?}
for f in ${FAMS:-jsonA npmA}; do for l in ${LANES:-v1 bin}; do
  F16_CORPUS=$C F16_FAMILY=$f F16_STORE=$W/stores/$f-$l F16_OUT=$OUT F16_LANE=$l F16_MAINT=${MAINT:-1} \
    $E -test.run 'TestF16Cost$' -test.count=1 -test.timeout=3h >/dev/null || echo "FAIL $f $l"
done; done
