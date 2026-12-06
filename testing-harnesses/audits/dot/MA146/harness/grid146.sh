#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
for v in base all remote; do
 (cd "$p/$v"; taskset -c "$mask" go test -c -o "$p/$v.test" .) > "$p/logs/build-$v.log" 2>&1
 if [ "$v" != base ]; then taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA146HintFallbackAndTrace$' > "$p/logs/parity-$v.log" 2>&1; fi
done
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then order=(base all remote); else order=(remote all base); fi
 for v in "${order[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/logs/grid-$v.log"
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^Test(MA145(CheckLanes|DeepVerify)|MA146VerifyRemoteGrid)$' >> "$p/logs/grid-$v.log" 2>&1
 done
done
