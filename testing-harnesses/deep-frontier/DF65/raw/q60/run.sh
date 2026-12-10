#!/bin/bash
# Q60-1 repro: run.sh TESTBIN TAG N [ENV...]  (TESTBIN from `go test -c`; run from the repo root)
# Appends "TAG ... pass=P fail=F" to ${OUT:-q60out}/summary.txt and keeps each failing run's output.
bin=$1; tag=$2; n=$3; shift 3
out=${OUT:-q60out}; mkdir -p "$out"
pass=0; fail=0
for i in $(seq 1 "$n"); do
  env GOGC=5 "$@" "$bin" -test.run '^TestP3_RepackCrashPointsWithPipelinedStaging$' -test.count=1 > "$out/$tag-$i.txt" 2>&1
  if [ $? -eq 0 ]; then pass=$((pass+1)); rm -f "$out/$tag-$i.txt"; else fail=$((fail+1)); fi
done
echo "$tag bin=$(sha256sum "$bin" | cut -c1-12) env=[$*] GOGC=5 runs=$n pass=$pass fail=$fail" >> "$out/summary.txt"
