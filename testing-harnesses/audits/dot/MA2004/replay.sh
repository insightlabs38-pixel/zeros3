#!/bin/bash
set -euo pipefail
p="$1"
for i in 0 1 2 3 4 5; do
 if (( i%2==0 )); then order=(stock candidate); else order=(candidate stock); fi
 for a in "${order[@]}"; do
  MA2004_PAIR="$i" MA2004_VARIANT="$a" "$p/$a.test" -test.short -test.v -test.run '^TestMA2004SignedCleanCacheRealization$' -test.timeout 75s
 done
done
