#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
for v in base tail list; do (cd "$p/$v";taskset -c "$mask" go test -c -o "$p/$v.test" .)> "$p/raw/build-$v.log" 2>&1; done
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 1 ];then order=(base tail list);else order=(list tail base);fi
 for v in "${order[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/raw/grid-$v.log"
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA149(VerifiedIndexCache|ConcurrentAuthenticatedInstall)$' >> "$p/raw/grid-$v.log" 2>&1
 done
done
touch "$p/raw/grid-qualified"
