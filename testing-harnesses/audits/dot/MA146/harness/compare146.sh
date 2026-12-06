#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
for v in base remote guard; do
 (cd "$p/shadow-$v"; taskset -c "$mask" go test -c -o "$p/shadow-$v.test" .) > "$p/logs/build-shadow-$v.log" 2>&1
 taskset -c "$mask" "$p/shadow-$v.test" -test.v -test.run '^TestMA146LooseShadowsColdCopies$' > "$p/logs/shadow-$v.log" 2>&1
done
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 1 ]; then order=(base guard); else order=(guard base); fi
 for v in "${order[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/logs/final-$v.log"
  taskset -c "$mask" "$p/shadow-$v.test" -test.v -test.run '^Test(MA145(CheckLanes|DeepVerify)|MA146VerifyRemoteGrid)$' >> "$p/logs/final-$v.log" 2>&1
 done
done
taskset -c "$mask" "$p/shadow-guard.test" -test.v -test.run '^Test(MA146(HintFallbackAndTrace|ReturnedBytesIgnoreProofWindows)|Verify_(CleanStoreOK|DetectsMissingChunk|DetectsCorruptChunkOnlyUnderDeep|DeepWholeObjectDigest_MismatchDetected)|P2_ReadsDuringWritesSealsAndOverwrites|Repack_CorruptPrimaryFallsBackToDuplicate)$' > "$p/logs/native-guard.log" 2>&1
cd "$p/shadow-guard"
taskset -c "$mask" go test -c -race -o "$p/shadow-guard-race.test" . > "$p/logs/build-shadow-guard-race.log" 2>&1
taskset -c "$mask" "$p/shadow-guard-race.test" -test.v -test.run '^Test(MA146(HintFallbackAndTrace|ReturnedBytesIgnoreProofWindows|LooseShadowsColdCopies|VerifyRemoteGrid)|Concurrency_VerifyDuringWrites|Verify_DetectsCorruptChunkOnlyUnderDeep|Repack_CorruptPrimaryFallsBackToDuplicate)$' > "$p/logs/race-guard.log" 2>&1
taskset -c "$mask" go vet . > "$p/logs/vet-guard.log" 2>&1
taskset -c "$mask" go build -trimpath -o "$p/guard-zeros3" zeros3.go > "$p/logs/build-guard-standalone.log" 2>&1
touch "$p/logs/guard-qualified"
