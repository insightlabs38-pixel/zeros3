#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); mkdir -p "$3"; scratch=$(realpath "$3")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
for v in base spanfd spanpool copy locator into; do
  w="$scratch/ma5-$v"
  git -C "$repo" worktree add --detach "$w" "$pin"
  (
    cd "$w"
    if [[ $v != base ]]; then
      git apply --check "$here/../patches/$v.patch"
      git apply "$here/../patches/$v.patch"
    fi
    cp "$here"/ma5_*_test.go "$here/../../MA4/code/ma4_probe_test.go" .
    "$go" test -c -o "$scratch/ma5-$v.test"
    "$scratch/ma5-$v.test" -test.v -test.run '^(TestMA5|TestB5BlockedRoundTrip$|TestDF23RemoteSpanBlocked$|TestDF29ParallelBlockDecode$|TestDF19InflateMatchesFlate$|TestDF21LocatorRunsDifferential$|TestDF21LocatorRunsLifecycle$)'
    if [[ $v != base ]]; then
      bash "$here/ab.sh" "$scratch" "$scratch/raw" "$v"
    fi
  )
done
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
