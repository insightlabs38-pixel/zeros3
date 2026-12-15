#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(mktemp -d /tmp/native-no-tests.XXXXXX)";trap 'rm -rf -- "$d"' EXIT
. "$r/run-tools/run_phase.sh"
cd "$d";export AUDIT_INPUT_KEY='empty runtime selector guard'
for phase in focus race;do
 code=0
 run_phase "$phase" "$phase.log" printf '%s\n' 'testing: warning: no tests to run' PASS || code=$?
 test "$code" = 3
 test ! -e "$phase.log.$phase.sha256"
 compgen -G "$phase.log.$phase.attempt.*" >/dev/null
 run_phase "$phase" "$phase.log" printf '%s\n' '=== RUN   TestKnown' '--- PASS: TestKnown (0.00s)' PASS
 test -f "$phase.log.$phase.sha256"
done
printf 'MA3459 exact: refused false-green normal/race, preserved attempts, accepted known test logs\n'
