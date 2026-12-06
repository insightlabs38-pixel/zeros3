#!/usr/bin/env bash
# Build base.test/preview.test from the ledger's MA194 source and preview.patch.
# Copy the two published *_test.go.txt files into each disposable module as .go.
# Run TestMA196BuildPacks with MA196_PACKS=256 MA196_ROWS=4096 MA196_ROOT=...
# Use the same native ext4 fixture (never the checkout) for both executables.
set -euo pipefail
p=${1:?directory containing base.test and candidate.test}; fixture=${2:?generated ext4 fixture}
for procs in 2 4; do
  mask=6,7; [ "$procs" = 4 ] && mask=4,5,6,7
  f="$p/confirm-p$procs.log"; : > "$f"
  for pattern in 'base candidate candidate base' 'candidate base base candidate' 'base candidate candidate base'; do
   for v in $pattern; do
     ZEROS3_LOCATOR_RESIDENT=0 GOMAXPROCS=$procs GOGC=73 MA188_ROOT="$fixture" MA188_REPEAT=4 MA188_VARIANT=$v taskset -c "$mask" "$p/$v.test" -test.run '^TestMA188OpenPanel$' -test.v >> "$f" 2>&1
   done
  done
done
