#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
for v in base packed stream; do
 (cd "$p/$v"; taskset -c "$mask" go test -c -o "$p/$v.test" .) > "$p/logs/build-$v.log" 2>&1
 if [ "$v" != base ]; then
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA145(ProofParity|WaitsForLoosePublication)$' > "$p/logs/parity-$v.log" 2>&1
 fi
done
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then ord=(base packed stream); else ord=(stream packed base); fi
 for v in "${ord[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/logs/grid-$v.log"
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA145(CheckLanes|DeepVerify)$' >> "$p/logs/grid-$v.log" 2>&1
 done
done
