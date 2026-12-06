#!/usr/bin/env bash
# Build bounds.test and paired.test in separate disposable packages using the
# published go.mod plus the matching _test.go.txt copied to bounds_test.go.
set -euo pipefail
p=${1:?binary directory}
for s in 13547 59811; do
 for cfg in '131072 uniform' '1048576 uniform' '4194304 uniform' '1048576 double' '4194304 wide' '1048575 uniform' '4194303 uniform' '8388608 uniform' '8388608 double'; do
   set -- $cfg
   LR131_N=$1 LR131_DIST=$2 LR131_SEED=$s taskset -c 3 "$p/bounds.test" -test.run '^TestLR131$' -test.v >"$p/bounds-$1-$2-$s.log" 2>&1
 done
 for cfg in '1048575 uniform' '4194304 uniform' '4194304 wide';do
   set -- $cfg
   LR131_N=$1 LR131_DIST=$2 LR131_SEED=$s taskset -c 3 "$p/paired.test" -test.run '^TestLR131$' -test.v >"$p/paired-$1-$2-$s.log" 2>&1
 done
done
