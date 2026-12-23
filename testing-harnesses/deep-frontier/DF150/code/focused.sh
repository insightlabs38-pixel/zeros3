#!/bin/sh
# The focused set of DF150: its own cases, all of DF140's (volumes share the changed code) and named neighbours.
# usage: focused.sh TEST_BINARY OUT [normal|retire]
cd "$(dirname "$0")/../../../.." || exit 1
re="^(TestDF150.*|FuzzDF150Decoders|TestDF140.*|FuzzDF140Decoders|$(paste -sd'|' testing-harnesses/deep-frontier/DF150/code/neighbours.txt))\$"
[ "$3" = retire ] && export ZEROS3_G1_RETIRE_ALL=1
"$1" -test.v -test.timeout 10m -test.run "$re" > "$2" 2>&1; echo "exit $?"
grep -hE '^(--- |FAIL|PASS|ok)' "$2" | sed 's/ (.*//' | awk '{print $1, $2}' | sort | uniq -c
