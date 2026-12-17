#!/usr/bin/env bash
# One process at a time. All repetitions use the same filesystem and exact builds.
set -euo pipefail
stock="$1"; candidate="$2"; out="$3"; stores="$4"
test -x "$out/baseline.test"; test -x "$out/candidate.test"
findmnt -no FSTYPE -T "$stores" |grep -qx ext4
regex="${PANEL_REGEX:-^Benchmark(RepPackedWholeCAR|FB02SnapshotSessionOpen1k)$}"
export TMPDIR="$stores" GOMAXPROCS=3
for row in 1 2 3; do
 for arm in a b c; do
  if [[ "$arm" == b ]]; then
   f="$out/candidate.test"; src="$candidate"
  else
   f="$out/baseline.test"; src="$stock"
  fi
  log="$out/panel${PANEL_SUFFIX:-}-$row-$arm.txt"
  if [[ -s "$log" ]] && grep -q '^PASS$' "$log";then continue;fi
  (cd "$src"; "$f" -test.run '^$' -test.bench "$regex" -test.benchmem -test.benchtime=2x) >"$log.tmp" 2>&1
  grep -qx PASS "$log.tmp"
  mv "$log.tmp" "$log"
 done
done
