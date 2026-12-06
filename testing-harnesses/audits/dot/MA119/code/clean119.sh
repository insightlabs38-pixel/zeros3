#!/usr/bin/env bash
# Run after qualification to avoid core/build interference from this audit.
set -euo pipefail
p=$1
a=$2
for _ in $(seq 1 200); do
    if grep -q '^PASS$' "$p/logs/final-root.log" 2>/dev/null && grep -q '^PASS$' "$p/logs/final-state.log" 2>/dev/null; then break; fi
    sleep 1
done
grep -q '^PASS$' "$p/logs/final-root.log"
grep -q '^PASS$' "$p/logs/final-state.log"
export MA100_MANAGED="$a/holdout/Microsoft.CodeAnalysis.Common-4.14.0.dll:$a/original/Newtonsoft.Json-13.0.4.dll"
export GOMAXPROCS=1 GOGC=100
dest="$p/timing-clean"
mkdir -p "$dest"
seq=(rebased prefix+hybrid+tail rebased rebased prefix+hybrid+tail rebased rebased rebased rebased prefix+hybrid+tail)
for k in "${!seq[@]}"; do
    f=${seq[$k]}
    TIMEFORMAT=$'%R\t%U\t%S'
    { time taskset -c 8 "$p/$f-native.test" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged' -test.benchtime=1x -test.benchmem > "$dest/$k-$f.log"; } 2> "$dest/$k-$f.cpu"
    grep -q '^PASS$' "$dest/$k-$f.log"
done
python "$p/code/whole119.py" "$dest" cpu > "$p/logs/clean-cpu.tsv"
python "$p/code/whole119.py" "$dest" native > "$p/logs/clean-native.tsv"
