#!/bin/sh
# The focused set of DF140: its own cases and the named neighbours. usage: focused.sh TEST_BINARY OUT [normal|retire]
cd "$(dirname "$0")/../../../.." || exit 1
re="^($(paste -sd'|' testing-harnesses/deep-frontier/DF140/code/neighbours.txt))\$"
[ "$3" = retire ] && export ZEROS3_G1_RETIRE_ALL=1
"$1" -test.v -test.timeout 10m -test.run "^(TestDF140.*|FuzzDF140Decoders)\$" > "$2.own" 2>&1 & a=$!
"$1" -test.v -test.timeout 10m -test.run "$re" > "$2.neighbours" 2>&1; b=$?
wait $a; a=$?
echo "exit own=$a neighbours=$b"
grep -hE '^(--- |FAIL|PASS|ok)' "$2.own" "$2.neighbours" | sort | uniq -c | sort -rn | grep -v 'PASS: ' ; grep -hc '^--- PASS' "$2.own" "$2.neighbours"
