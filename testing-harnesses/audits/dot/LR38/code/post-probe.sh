#!/usr/bin/env bash
set -euo pipefail
d=$1
for i in {1..210};do
  if grep -q '^PASS$' raw/probe-direct-probe-2.txt 2>/dev/null && grep -q '^PASS$' raw/probe-direct-interleaved-2.txt 2>/dev/null; then break; fi
  sleep 2
done
grep -q '^PASS$' raw/probe-direct-probe-2.txt
grep -q '^PASS$' raw/probe-direct-interleaved-2.txt
python3 code/follow_summary.py
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/lr38/tmp"
bash code/qualify.sh "$d/lr38" interleaved no
