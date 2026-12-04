#!/usr/bin/env bash
set -euo pipefail
# Usage: run.sh <repository> <go-1.27.0-binary> <empty-scratch>
repo=$(realpath "$1"); go=$(realpath "$2"); mkdir -p "$3"; scratch=$(realpath "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
for variant in base stream bind ordinal scrub cursor-status; do
 w="$scratch/ma4-$variant"
 git -C "$repo" worktree add --detach "$w" "$pin"
 (
  cd "$w"
  if [[ $variant != base ]]; then
   git apply --check "$here/../patches/$variant.patch"
   git apply "$here/../patches/$variant.patch"
  fi
  cp "$here/ma4_probe_test.go" .
  "$go" test -c -o "$scratch/ma4-$variant.test"
  "$scratch/ma4-$variant.test" -test.v -test.run '^(TestMA4|TestDF21LocatorRuns(Differential|StalePack|Lifecycle)$|TestDF14OrdinalExact$|TestFB07ScrubPhysicalDamageAndResume$)'
 )
done
bash "$here/ab.sh" "$scratch" "$scratch/raw" stream bind ordinal scrub
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
