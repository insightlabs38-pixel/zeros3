#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2; cd "$p/shared"
taskset -c "$mask" go test -c -o "$p/shared.test" . > "$p/build-shared.log" 2>&1
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 1 ];then ord=(base shared);else ord=(shared base);fi
 for v in "${ord[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/granular-$v.log"
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA147PackedLanes$' >> "$p/granular-$v.log" 2>&1
 done
done
taskset -c "$mask" "$p/shared.test" -test.v -test.run '^Test(MA147(BlockDigestParity|BlockDictionaryParity|RemoteBlockedProof|NativeCorruptionFallback)|DF23(NativeColdRoundTrip|RebalanceRecodeOffload)|Verify_(CleanStoreOK|DetectsCorruptChunkOnlyUnderDeep)|Repack_(CrashPoints|CorruptPrimaryFallsBackToDuplicate))$' > "$p/native-shared.log" 2>&1
taskset -c "$mask" go test -c -race -o "$p/shared-race.test" . > "$p/build-shared-race.log" 2>&1
taskset -c "$mask" "$p/shared-race.test" -test.v -test.count=2 -test.run '^Test(MA147(BlockDigestParity|BlockDictionaryParity|RemoteBlockedProof|NativeCorruptionFallback)|Concurrency_VerifyDuringWrites|Repack_CorruptPrimaryFallsBackToDuplicate)$' > "$p/race-shared.log" 2>&1
taskset -c "$mask" go vet . > "$p/vet-shared.log" 2>&1
taskset -c "$mask" go build -trimpath -o "$p/shared-zeros3" zeros3.go > "$p/build-shared-standalone.log" 2>&1
touch "$p/shared-qualified"
