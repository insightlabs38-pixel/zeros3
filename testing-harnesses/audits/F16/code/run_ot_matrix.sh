#!/bin/bash
# F16 OT-1 decomposition matrix: T=<f16ot.test binary> C=<corpus dir> W=<work dir> OUT=<jsonl>
# MATRIX=<file> (default: the built-in list); each line: label codec value-block inline dict.
# Stores are rebuilt from scratch per run and removed after it. KEEP, KEEPLOG pass through.
T=${T:?}; C=${C:?}; W=${W:?}; OUT=${OUT:?}
FAMS=${FAMS:-jsonA npmA}
default_matrix() { cat <<'M'
flate64k flate 65536 65536 0
flate16k flate 16384 65536 0
flate4k flate 4096 65536 0
flate-perobj flate 1 65536 0
lzrc64k lzrc 65536 65536 0
lzrc-perobj lzrc 1 65536 0
raw64k raw 65536 65536 0
flate-perobj-dict flate 1 65536 1
lzrc-perobj-dict lzrc 1 65536 1
lzrc16k-dict lzrc 16384 65536 1
lzrc64k-dict lzrc 65536 65536 1
M
}
{ if [ -n "$MATRIX" ]; then cat "$MATRIX"; else default_matrix; fi; } | while read -r label codec vb inl dict; do
  [ -z "$label" ] && continue
  for f in $FAMS; do
    F16_CORPUS=$C F16_FAMILY=$f F16_STORE=$W/stores/ot-$f-$label F16_OUT=$OUT F16_OT_LABEL=$label \
    F16_OT_CODEC=$codec F16_OT_VBLOCK=$vb F16_OT_INLINE=$inl F16_OT_DICT=$dict F16_OT_KEEP=${KEEP:-0} \
    F16_OT_KEEPLOG=${KEEPLOG:-0} $T -test.run 'TestF16OTCost$' -test.count=1 >/dev/null || echo "FAIL $f $label"
    rm -rf $W/stores/ot-$f-$label
  done
done
