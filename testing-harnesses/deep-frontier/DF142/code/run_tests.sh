#!/bin/bash
# run_tests.sh OUTDIR: the named DF142 selection (no pattern selects tests this work does not touch)
cd "$(dirname "$0")/../../../.." || exit 1
OUT=$1 L=testing-harnesses/deep-frontier/DF142/code; T=$(mktemp -d); mkdir -p "$OUT"
pat() { echo "^($(cat "$@" | paste -sd'|'))\$"; }
NEW='^TestDF142'
go test -c -o "$T/n" . && go test -race -c -o "$T/r" . || exit 1
one() { # name mode binary pattern
  local t0=$SECONDS
  { echo "engine blob $(git hash-object zeros3.go), $(go version | cut -d' ' -f3), mode $2, selection $4"; ZEROS3_G1_RETIRE_ALL=$([ "$2" = retire-all ] && echo 1) \
    "$3" -test.run "$4" -test.v -test.timeout 20m 2>&1 | grep -E '^(---|    ---|PASS|FAIL|panic|WARNING: DATA RACE)|_test.go:[0-9]+: .*(want|fail)'; echo "exit ${PIPESTATUS[0]}, $((SECONDS - t0)) s"; } > "$OUT/$1.txt"
}
one new-normal normal "$T/n" "$NEW" & one existing-normal normal "$T/n" "$(pat $L/existing_tests.txt)" & one process-normal normal "$T/n" "$(pat $L/process_tests.txt)" &
wait
one new-retire-all retire-all "$T/n" "$NEW" & one existing-retire-all retire-all "$T/n" "$(grep -v 'DF45\|B4\|P3' $L/existing_tests.txt | pat)" &
one race race "$T/r" '^(TestDF142.*|TestDF38RolesAndCopies|TestB4WriterExclusion|TestB4SharedReaderProcessDefersUnlink|TestDF31SharedOpenerDefersStubs)$' &
wait
rm -r "$T"
tail -qn 1 "$OUT"/*.txt
