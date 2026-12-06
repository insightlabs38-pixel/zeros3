#!/usr/bin/env bash
# Compile exact stock and candidate binaries with native_fill_test.go.txt.
set -euo pipefail
p=${1:?binary directory};export MA201_ROOT=${2:?ext4 fixture directory}
export MA201_FIXED=1 GOMAXPROCS=1 GOGC=200
ln -f "$p/fixed-base.test" "$p/fixed-control.test"
for w in 1 4;do for pct in 0 100;do
 f="$p/fixed-$w-$pct.log"; : > "$f"
 for order in 'base candidate control' 'candidate control base' 'control base candidate' 'base control candidate' 'control candidate base' 'candidate base control';do for v in $order;do
  MA201_VARIANT=$v MA201_WORKERS=$w MA201_PCT=$pct taskset -c 2 "$p/fixed-$v.test" -test.run '^TestMA201Native$' -test.v >>"$f" 2>&1
 done;done
done;done
