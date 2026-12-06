#!/usr/bin/env bash
# Run six linked native variants against four independently selected real assets.
set -euo pipefail
p=$1
original=$2
held=$3
new=$4
export MA100_MANAGED="$held/Microsoft.CodeAnalysis.Common-4.14.0.dll:$original/Newtonsoft.Json-13.0.4.dll:$new/Mono.Cecil-0.11.6.dll:$new/YamlDotNet-16.3.0.dll"
export GOMAXPROCS=1 GOGC=100
: > "$p/logs/control-native-progress.tsv"
for name in rebased prefix prefix+dense+tail prefix+adaptive+tail tail dense extent; do
  f="$p/$name-native.test"
  for _ in $(seq 1 240); do test -x "$f" && break; sleep 1; done
  test -x "$f"
  taskset -c 8 "$f" -test.run '^TestMA100NativeManaged$' -test.v > "$p/logs/native-$name.log" 2>&1
  grep -q '^PASS$' "$p/logs/native-$name.log"
  [[ "$name" == rebased ]] || python "$p/code/compare-wire.py" "$p/logs/native-rebased.log" "$p/logs/native-$name.log" 24 > "$p/logs/native-$name.tsv"
  printf '%s\t24\tPASS\n' "$name" >> "$p/logs/control-native-progress.tsv"
done
