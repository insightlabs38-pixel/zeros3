#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); mkdir -p "$3"; scratch=$(realpath "$3")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
mkdir -p "$scratch/raw"
for v in base queue estimate dict buffer; do
 w="$scratch/ma7-$v"
 git -C "$repo" worktree add --detach "$w" "$pin"
 (
  cd "$w"
  if [[ $v != base ]]; then git apply --check "$here/../patches/$v.patch"; git apply "$here/../patches/$v.patch"; fi
  cp "$here/ma7_probe_test.go" .
  "$go" test -c -o "$scratch/ma7-$v.test"
  "$scratch/ma7-$v.test" -test.v -test.run '^(TestMA7|TestP1C_SmallPutUsesSegmentAndSurvivesRestart$|TestP1C_MultipartCopyAndBundleRoundTripThroughSegments$|TestP1C_RecoveryDropsUnusedAndBadSegments$|TestFB03_SegmentDedupAgainstLooseChunks$|TestB5DictionaryCopy$)' > "$scratch/raw/qual-$v.log"
  if [[ $v != base ]]; then bash "$here/ab.sh" "$scratch" "$scratch/raw" "$v"; fi
 )
done
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
