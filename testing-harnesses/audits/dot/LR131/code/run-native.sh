#!/usr/bin/env bash
# MA197 selected baseline; build candidate by applying the lab patch.
# Copy native_test.go.txt into both isolated modules. See MA196 fixture and
# MA197 calibration for constructing and opening native persistently indexed packs.
set -euo pipefail
p=${1:?binary directory}
export MA197_ROOT=${2:?existing four-run ext4 native fixture}
export ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_LOCATOR_ROW_CACHE_KIB=4096 LR131_COMPACT=1
export GOMAXPROCS=1 GOGC=200
ln -f "$p/held-base.test" "$p/held-control.test"
for pct in 0 2 20 100; do for batch in 0 1; do
 f="$p/held-$pct-$batch.log"; : > "$f"
 for order in 'base candidate control' 'candidate control base' 'control base candidate' 'base control candidate' 'control candidate base' 'candidate base control'; do for v in $order; do
  MA197_VARIANT=$v MA197_PCT=$pct MA197_BATCH=$batch taskset -c 2 "$p/held-$v.test" -test.run '^TestMA197Native$' -test.v >> "$f" 2>&1
 done;done
done;done
# Repeat the identical panel for 512x8192 packs with a private, prebuilt
# run fixture and 4186112 resident cap (resulting in two persisted runs).
# The archived native panel pinned that larger cell to core 6.
