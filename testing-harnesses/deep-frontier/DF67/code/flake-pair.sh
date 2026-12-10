#!/bin/sh
# flake-pair.sh ROUNDS REGEX BASE CAND : each round runs the two race binaries
# on one test at the same time (same load), prints "bin round pass|FAIL ...".
rounds=$1; re=$2; a=$3; b=$4; out=${TMPDIR:-/tmp}/flake-pair.$$
for r in $(seq 1 "$rounds"); do
  "$a" -test.run "$re" -test.count 1 > "$out.a" 2>&1 & pa=$!
  "$b" -test.run "$re" -test.count 1 > "$out.b" 2>&1 & pb=$!
  wait $pa $pb
  for x in a b; do
    n=$a; [ $x = b ] && n=$b
    if grep -q '^PASS$' "$out.$x"; then echo "$(basename "$n") $r pass"
    else echo "$(basename "$n") $r FAIL $(grep -m1 -E '^panic:|fatal error|_test.go:[0-9]+:|DATA RACE' "$out.$x" | cut -c1-150)"; fi
  done
done
rm -f "$out.a" "$out.b"
