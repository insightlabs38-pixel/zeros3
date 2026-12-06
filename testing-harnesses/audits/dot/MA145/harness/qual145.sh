#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
for v in base stream; do (cd "$p/final-$v"; taskset -c "$mask" go test -c -o "$p/final-$v.test" .) > "$p/logs/build-final-$v.log" 2>&1; done
for cohort in 1 2 3 4 5 6; do
 if [ $((cohort%2)) = 1 ]; then order=(base stream); else order=(stream base); fi
 for v in "${order[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$cohort" "$v" >> "$p/logs/declared-$v.log"
  taskset -c "$mask" "$p/final-$v.test" -test.v -test.run '^TestMA145DeclaredSmallLayouts$' >> "$p/logs/declared-$v.log" 2>&1
 done
done
for v in base stream; do
 taskset -c "$mask" "$p/final-$v.test" -test.v -test.run '^TestMA145RemoteVerify$' > "$p/logs/remote-$v.log" 2>&1
done
taskset -c "$mask" "$p/final-stream.test" -test.v -test.run '^TestMA145DefaultControl$' > "$p/logs/default-final.log" 2>&1
taskset -c "$mask" "$p/final-stream.test" -test.v -test.run '^Test(Verify_(CleanStoreOK|DetectsMissingChunk|DetectsCorruptChunkOnlyUnderDeep|DeepWholeObjectDigest_MultiChunkObject|DeepWholeObjectDigest_MismatchDetected)|MA145(ProofParity|WaitsForLoosePublication)|Repack_(CorruptPrimaryFallsBackToDuplicate|CrashPoints)|P2_ReadsDuringWritesSealsAndOverwrites)$' > "$p/logs/native-final.log" 2>&1
cd "$p/final-stream"
taskset -c "$mask" go test -c -race -o "$p/final-race.test" . > "$p/logs/build-final-race.log" 2>&1
taskset -c "$mask" "$p/final-race.test" -test.v -test.count=2 -test.run '^Test(MA145(ProofParity|WaitsForLoosePublication|RemoteVerify)|Verify_(CleanStoreOK|DetectsCorruptChunkOnlyUnderDeep)|Concurrency_VerifyDuringWrites|Repack_CorruptPrimaryFallsBackToDuplicate)$' > "$p/logs/race-final.log" 2>&1
taskset -c "$mask" go vet . > "$p/logs/vet-final.log" 2>&1
taskset -c "$mask" go build -trimpath -o "$p/final-zeros3" zeros3.go > "$p/logs/standalone-final.log" 2>&1
touch "$p/logs/qualified"
