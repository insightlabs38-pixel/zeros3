#!/usr/bin/env bash
set -euo pipefail
d=$1
for i in {1..150}; do
  have=0
  for p in stock target none; do
    if [ -s "raw/window-$p-34-3.rss" ] && grep -q '^PASS$' "raw/window-$p-34-3.txt"; then have=$((have+1)); fi
  done
  [ "$have" != 3 ] || break
  sleep 2
done
test "$have" = 3
python3 code/summarize.py 3
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/ma59/tmp"
bash code/qualify.sh "$d/ma59/composed" "$d/lr37/tmp/native-fixtures" "$d/ma59/raw"
python3 code/report.py
