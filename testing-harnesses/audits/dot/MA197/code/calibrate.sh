#!/usr/bin/env bash
# Generate 256x4096 fixture with TestMA196BuildPacks (see MA196).
# Initialize persisted runs once using ZEROS3_LOCATOR_RESIDENT=32768 and MA197_PREPARE=1.
# Build both isolated executables with native_lookup_test.go.txt copied to *.go.
set -euo pipefail
p=${1:?binary directory}
export MA197_ROOT=${2:?existing persisted run fixture}
export ZEROS3_LOCATOR_RESIDENT=32768 GOMAXPROCS=1 GOGC=200
ln -f "$p/base.test" "$p/control.test"
for cache in 4096 0; do
export ZEROS3_LOCATOR_ROW_CACHE_KIB=$cache
for pct in 0 2 100; do for batch in 0 1; do
 f="$p/calibrated-$cache-$pct-$batch.log"; : > "$f"
 for order in 'base candidate control' 'candidate control base' 'control base candidate' 'base control candidate' 'control candidate base' 'candidate base control'; do for v in $order; do
   MA197_VARIANT=$v MA197_PCT=$pct MA197_BATCH=$batch taskset -c 0 "$p/$v.test" -test.run '^TestMA197Native$' -test.v >> "$f" 2>&1
 done;done
done;done;done
