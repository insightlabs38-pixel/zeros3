#!/usr/bin/env bash
# flake.sh A_BIN B_BIN TEST ROUNDS OUT: ROUNDS x (4 concurrent runs of A, then 4 of B) under ZEROS3_G1_RETIRE_ALL=1 (the hook lane), counts per binary.
A=$1 B=$2 T=$3 R=$4 OUT=$5; : >"$OUT"
one() { d=$(mktemp -d); cd "$d"; if ZEROS3_G1_RETIRE_ALL=1 "$1" -test.run "^$T\$" -test.count 1 >"$d/log" 2>&1; then echo "$2 pass" >>"$OUT"; else echo "$2 fail $(grep -m1 "zeros3_.*_test.go:[0-9]*:" "$d/log" | cut -c1-160)" >>"$OUT"; fi; cd /; rm -rf "$d"; }
for r in $(seq $R); do
  for i in 1 2 3 4; do one "$A" A & done; wait
  for i in 1 2 3 4; do one "$B" B & done; wait
done
sort "$OUT" | uniq -c
