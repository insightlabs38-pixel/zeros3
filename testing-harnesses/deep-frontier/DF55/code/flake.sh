#!/usr/bin/env bash
# flake.sh BIN TEST N OUT: run TEST N times, 4 at a time (load like t1run's 4 jobs); count runtime heap faults and failures.
BIN=$1 T=$2 N=$3 OUT=$4; : >"$OUT"
for i in $(seq $N); do
  ( d=$(mktemp -d); cd "$d"; if "$BIN" -test.run "^$T\$" -test.count 1 >"$d/log" 2>&1; then echo "pass" >>"$OUT"; else if grep -q 'marked free object\|fatal error' "$d/log"; then echo "heapfault" >>"$OUT"; else echo "fail" >>"$OUT"; fi; fi; rm -rf "$d" ) &
  if (( i % 4 == 0 )); then wait; fi
done; wait
sort "$OUT" | uniq -c
