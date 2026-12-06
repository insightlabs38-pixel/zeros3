#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
for i in $(seq 1 150); do [ ! -f "$p/raw/grid-qualified" ] || break; sleep 1; done
test -f "$p/raw/grid-qualified";cd "$p/isolated"
taskset -c "$mask" go test -c -o "$p/isolated.test" . > "$p/raw/build-isolated.log" 2>&1
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 1 ]; then ord=(base isolated); else ord=(isolated base); fi
 for v in "${ord[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/raw/isol-grid-$v.log"
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA148RemotePlan$' >> "$p/raw/isol-grid-$v.log" 2>&1
 done
done
taskset -c "$mask" "$p/isolated.test" -test.v -test.run '^Test(MA148RangeTableExact|DF23(RemoteSpanRaw|RemoteSpanBlocked|NativeRemoteSpans|NativeColdRoundTrip)|MA147(RemoteBlockedProof|NativeCorruptionFallback))$' > "$p/raw/native-isolated.log" 2>&1
taskset -c "$mask" go test -c -race -o "$p/isolated-race.test" . > "$p/raw/build-isolated-race.log" 2>&1
taskset -c "$mask" "$p/isolated-race.test" -test.v -test.run '^Test(MA148(RemotePlan|RangeTableExact)|DF23(RemoteSpanBlocked|NativeRemoteSpans)|MA147RemoteBlockedProof)$' > "$p/raw/race-isolated.log" 2>&1
taskset -c "$mask" go vet . > "$p/raw/vet-isolated.log" 2>&1
taskset -c "$mask" go build -trimpath -o "$p/isolated-zeros3" zeros3.go > "$p/raw/build-isolated-standalone.log" 2>&1
touch "$p/raw/isolated-qualified"
