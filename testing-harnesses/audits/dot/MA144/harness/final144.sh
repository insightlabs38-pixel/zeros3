#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2
cd "$p/guarded"
taskset -c "$mask" go test -c -o "$p/guarded.test" . > "$p/logs/build-guarded.log" 2>&1
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 1 ]; then ord=(base-final guarded); else ord=(guarded base-final); fi
 for v in "${ord[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/logs/guardgrid-$v.log"
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA144ProofGrid$' >> "$p/logs/guardgrid-$v.log" 2>&1
 done
done
python3 "$p/code/stats144.py" base="$p/logs/guardgrid-base-final.log" guarded="$p/logs/guardgrid-guarded.log" > "$p/logs/guardgrid.tsv"
taskset -c "$mask" "$p/guarded.test" -test.v -test.run '^Test(MA144(ProofParity|RemoteProof|ScratchBound)|TierRebalance_(MixedPacksAreRewritten|DriftAndDuplicatesConverge|CrashPointsConverge)|DF23(RebalanceRecodeOffload|NativeColdRoundTrip)|FB07SealedRawCarry)$' > "$p/logs/native-guard.log" 2>&1
taskset -c "$mask" go test -c -race -o "$p/guarded-race.test" . > "$p/logs/build-guarded-race.log" 2>&1
taskset -c "$mask" "$p/guarded-race.test" -test.v -test.count=2 -test.run '^Test(MA144(ProofParity|RemoteProof|ScratchBound)|TierRebalance_(MixedPacksAreRewritten|DriftAndDuplicatesConverge)|FB07SealedRawCarry)$' > "$p/logs/race-guard.log" 2>&1
taskset -c "$mask" go vet . > "$p/logs/vet-guard.log" 2>&1
taskset -c "$mask" go build -trimpath -o "$p/guarded-zeros3" zeros3.go > "$p/logs/standalone-guard.log" 2>&1
touch "$p/logs/guard-complete"
