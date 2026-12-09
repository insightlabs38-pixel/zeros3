#!/usr/bin/env bash
# flake.sh A_BIN B_BIN TEST ROUNDS OUT: ROUNDS x (4 concurrent runs of A, then 4 of B) under ZEROS3_G1_RETIRE_ALL=1
# (the authority hook lane) with 2 CPU hogs, as DF54/DF56; counts per binary and failure signature.
A=$1 B=$2 T=$3 R=$4 OUT=$5; : >"$OUT"
one() { d=$(mktemp -d); cd "$d"; if ZEROS3_G1_RETIRE_ALL=1 "$1" -test.run "^$T\$" -test.count 1 >"$d/log" 2>&1; then echo "$2 pass" >>"$OUT"; else echo "$2 fail $(grep -m1 -o "zeros3_[a-z0-9_]*_test.go:[0-9]*:.*" "$d/log" | cut -c1-120)" >>"$OUT"; fi; cd /; rm -rf "$d"; }
for h in 1 2; do sh -c 'while :; do :; done' & hogs="$hogs $!"; disown $!; done
trap 'kill $hogs 2>/dev/null' EXIT
for r in $(seq $R); do
  for i in 1 2 3 4; do one "$A" A & done; wait
  for i in 1 2 3 4; do one "$B" B & done; wait
done
sort "$OUT" | uniq -c
