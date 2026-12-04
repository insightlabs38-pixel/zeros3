#!/usr/bin/env bash
set -euo pipefail
work=${1:?pinned detached source worktree}
out=${2:?absolute output directory}
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
cp "$here/lr2_geometry_test.go" "$work/"
cd "$work"
export GOMAXPROCS=4
go version
go test -c -o "$out/lr2.test" .
"$out/lr2.test" -test.run '^TestLR2Geometry$' -test.v >"$out/qualification.txt"
for trial in {1..5}; do
 printf '# trial %s\n' "$trial"
 # Alternate family order without running comparisons concurrently.
 case $((trial % 2)) in
  1) order=(fixed cluster outlier);;
  0) order=(outlier cluster fixed);;
 esac
 for family in "${order[@]}"; do
  "$out/lr2.test" -test.run '^$' -test.bench "^BenchmarkLR2Row$/$family/" -test.benchtime=130ms -test.cpu=4
 done
done > "$out/timing.txt"
python3 "$here/summarize.py" "$out/qualification.txt" "$out/timing.txt" "$out"
