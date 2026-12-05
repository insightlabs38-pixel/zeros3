#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
get() { grep -o 'authority_fingerprints=.*' "$1"; }
diff -u <(get raw/stock-normalized.txt) <(get raw/test-clippedring.txt)
diff -u <(get raw/stock-normalized.txt) <(get raw/race.txt)
for i in 1 2 3 4 5; do
  diff -u <(grep -o 'recipe_root=.*' "raw/pair-stock-deep-$i-stock.txt" | sort -u) <(grep -o 'recipe_root=.*' "raw/pair-stock-deep-$i-deep.txt" | sort -u)
done
echo NORMALIZED_AUTHORITY_RECORDS_AND_ZIP_RECIPE_ROOTS_MATCH
