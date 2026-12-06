#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
cd "$p/cold"
taskset -c "$mask" go test -c -o "$p/cold.test" . > "$p/logs/build-cold.log" 2>&1
for i in $(seq 1 150); do [ ! -f "$p/logs/control-qualified" ] || break; sleep 1; done
test -f "$p/logs/control-qualified"
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 1 ]; then ord=(base cold); else ord=(cold base); fi
 for v in "${ord[@]}"; do
  bin="$p/$v.test"; [ "$v" != base ] || bin="$p/shadow-base.test"
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/logs/cold-grid-$v.log"
  taskset -c "$mask" "$bin" -test.v -test.run '^Test(MA145DeepVerify|MA146VerifyRemoteGrid)$' >> "$p/logs/cold-grid-$v.log" 2>&1
 done
done
taskset -c "$mask" "$p/cold.test" -test.v -test.run '^Test(MA146(HintFallbackAndTrace|ReturnedBytesIgnoreProofWindows|LocalControl|LooseShadowsColdCopies)|Verify_(CleanStoreOK|DetectsMissingChunk|DetectsCorruptChunkOnlyUnderDeep|DeepWholeObjectDigest_MismatchDetected)|P2_ReadsDuringWritesSealsAndOverwrites|Repack_CorruptPrimaryFallsBackToDuplicate)$' > "$p/logs/native-cold.log" 2>&1
taskset -c "$mask" go test -c -race -o "$p/cold-race.test" . > "$p/logs/build-cold-race.log" 2>&1
taskset -c "$mask" "$p/cold-race.test" -test.v -test.run '^Test(MA146(HintFallbackAndTrace|ReturnedBytesIgnoreProofWindows|LooseShadowsColdCopies|VerifyRemoteGrid)|Concurrency_VerifyDuringWrites|Verify_DetectsCorruptChunkOnlyUnderDeep|Repack_CorruptPrimaryFallsBackToDuplicate)$' > "$p/logs/race-cold.log" 2>&1
taskset -c "$mask" go vet . > "$p/logs/vet-cold.log" 2>&1
taskset -c "$mask" go build -trimpath -o "$p/cold-zeros3" zeros3.go > "$p/logs/standalone-cold.log" 2>&1
touch "$p/logs/cold-qualified"
