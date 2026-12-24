#!/bin/bash
# run_tests.sh REPO OUTDIR LABEL: F51 focused selection on one checkout (pin or candidate), after F50's runner.
# New tests (TestF51*, candidate only), named neighbours (code/neighbours.txt: tests that call stats, the upload
# slot gate or the reachability scan), each in normal and retire-all mode, and the race detector on the new tests
# and the slot gate test.
REPO=$1 OUT=$2 LBL=$3 L=$(cd "$(dirname "$0")" && pwd); T=$(mktemp -d); mkdir -p "$OUT"
cd "$REPO" || exit 1
pat() { echo "^($(paste -sd'|' "$1"))\$"; }
go test -c -o "$T/n" . && go test -race -c -o "$T/r" . || exit 1
one() { # name mode binary pattern
  local t0=$SECONDS
  { echo "engine blob $(git hash-object zeros3.go), $(go version | cut -d' ' -f3), mode $2"; ZEROS3_G1_RETIRE_ALL=$([ "$2" = retire-all ] && echo 1) \
    "$3" -test.run "$4" -test.v -test.timeout 30m 2>&1 | grep -E '^(--- |PASS|FAIL|panic|WARNING: DATA RACE)'; echo "exit ${PIPESTATUS[0]}, $((SECONDS - t0)) s"; } > "$OUT/$LBL-$1.txt"
}
one neighbours-normal normal "$T/n" "$(pat $L/neighbours.txt)"
one neighbours-retire-all retire-all "$T/n" "$(pat $L/neighbours.txt)"
if grep -q 'func TestF51' *_test.go 2>/dev/null; then
  one new-normal normal "$T/n" '^TestF51'
  one new-retire-all retire-all "$T/n" '^TestF51'
  one race race "$T/r" '^(TestF51.*|TestDF26SlotGate)$'
fi
rm -r "$T"
for f in "$OUT/$LBL"-*.txt; do echo "$(basename $f): $(grep -c '^--- PASS' $f) pass, $(grep -c '^--- FAIL' $f) fail, $(tail -1 $f)"; done
