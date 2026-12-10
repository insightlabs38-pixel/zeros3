#!/bin/sh
# flake.sh ROUNDS REGEX BIN... : alternate race binaries on one test; prints
# "bin pass|FAIL <first failure line>". Run from the repository root; extra
# environment (GOGC, ZEROS3_G1_RETIRE_ALL) is inherited.
rounds=$1; re=$2; shift 2
for r in $(seq 1 "$rounds"); do for b in "$@"; do
  out=$("$b" -test.run "$re" -test.count 1 2>&1)
  if echo "$out" | grep -q '^PASS$'; then echo "$(basename "$b") pass"
  else echo "$(basename "$b") FAIL $(echo "$out" | grep -m1 -E '_test.go:[0-9]+:|^panic|fatal error|DATA RACE' | cut -c1-160)"; fi
done; done
