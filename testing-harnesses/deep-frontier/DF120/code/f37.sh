#!/bin/sh
# DF120 C: F37 protection model on the DF120 lab stores. f37.sh <scratch> <store-build-dir> <label> <out-dir>
# Builds f37sim from audit/f37 (pinned) with protect-range.patch (range-only rebuild, DF120), then runs
# static layouts, failure classes and pack lifecycle on the last inventory step (all MODELLED from real
# layouts), and the physical rebuild (REAL bytes, disposable copy) whole-shard vs range-only.
set -e
here=$(cd "$(dirname "$0")" && pwd)
S=$1; B=$2; L=$3; O=$4
F37=2de4719f77a7a4450ba6ca94292fbdafbc1a6fed
if [ ! -x "$S/f37sim" ]; then
  rm -rf "$S/f37src" && mkdir -p "$S/f37src"
  git -C "$here" archive $F37 testing-harnesses/audits/F37/code/protect | tar -x -C "$S/f37src"
  (cd "$S/f37src" && patch -s -p0 < "$here/protect-range.patch")
  (cd "$S/f37src/testing-harnesses/audits/F37/code/protect" && go build -o "$S/f37sim" ./cmd/f37sim)
fi
mkdir -p "$O"
"$S/f37sim" static -inv "$B/inv" -budgets 0.125,0.25,0.5 -label "$L" > "$O/static-$L.jsonl"
"$S/f37sim" fail -inv "$B/inv" -budgets 0.25 -classes single,multi2,sector64,meta -label "$L" > "$O/fail-$L.jsonl"
"$S/f37sim" life -inv "$B/inv" -label "$L" > "$O/life-$L.jsonl"
python3 "$here/stable.py" "$B/inv" "$L" > "$O/stable-$L.jsonl"
for r in false true; do
  rm -rf "$S/rep/phys-w" && mkdir -p "$S/rep" && cp -a "$B/store" "$S/rep/phys-w"
  "$S/f37sim" phys -inv "$B/inv" -src "$B/store" -work "$S/rep/phys-w" -arm stream-rs2 -budget 0.25 -lose 2 -seed 7 -range=$r -label "$L" >> "$O/phys-$L.jsonl"
done
