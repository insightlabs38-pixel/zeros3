#!/usr/bin/env bash
set -euo pipefail
p=$1; old=$2; original=$3; held=$4; new=$5
export MA100_MANAGED="$held/Microsoft.CodeAnalysis.Common-4.14.0.dll:$original/Newtonsoft.Json-13.0.4.dll:$new/FSharp.Core-10.0.100.dll:$new/System.Linq-R2R-10.0.4.dll"
export GOMAXPROCS=1 GOGC=100
: > "$p/logs/native-matrix.tsv"
for n in baseline flat width+narrow packed flat+width+narrow flat+width+packed encode decode width+layout; do
  f="$p/$n-native.test"; if [[ "$n" == baseline ]]; then f="$old"; fi
  for _ in $(seq 1 120); do test -x "$f" && break; sleep 1; done
  test -x "$f"
  taskset -c 8 "$f" -test.run '^TestMA100NativeManaged$' -test.v > "$p/logs/native-matrix-$n.log" 2>&1
  grep -q '^PASS$' "$p/logs/native-matrix-$n.log"
  [[ "$n" == baseline ]] || python "$p/code/compare-wire.py" "$p/logs/native-matrix-baseline.log" "$p/logs/native-matrix-$n.log" 24 > "$p/logs/matrix-$n.tsv"
  printf '%s\t24\tPASS\n' "$n" >> "$p/logs/native-matrix.tsv"
done
