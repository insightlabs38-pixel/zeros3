#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
. ./run_phase.sh
d=$(mktemp -d)
trap 'rm -rf -- "$d"' EXIT
export AUDIT_INPUT_KEY=go-linux-demo-input1
run_phase focused "$d/focused.log" bash -c 'printf "start\n">>"$1";printf "PASS\n"' _ "$d/executions"
run_phase focused "$d/focused.log" bash -c 'printf "start\n">>"$1";printf "PASS\n"' _ "$d/executions"
test "$(wc -l <"$d/executions")" = 1
# Same source + phase, different argv is not a cache hit.
run_phase focused "$d/focused.log" bash -c 'printf "updated\n">>"$1";printf "PASS\n"' _ "$d/executions"
test "$(wc -l <"$d/executions")" = 2
# Tampered logs do not count as completed.
printf 'stale\n' >>"$d/focused.log"
run_phase focused "$d/focused.log" bash -c 'printf "updated\n">>"$1";printf "PASS\n"' _ "$d/executions"
test "$(wc -l <"$d/executions")" = 3
# Incomplete/failed work must not produce a cache hit or destroy prior valid logs.
if run_phase race "$d/race.log" bash -c 'printf "incomplete\n";kill -TERM $$'; then exit 4; else test "$?" = 143; fi
test ! -e "$d/race.log.race.sha256"
grep -q incomplete "$d"/race.log.race.attempt.*
run_phase race "$d/race.log" bash -c 'printf "PASS\n"'
test -f "$d/race.log.race.sha256"
export AUDIT_INPUT_KEY=go-linux-demo-input2
run_phase focused "$d/focused.log" bash -c 'printf "updated\n">>"$1";printf "PASS\n"' _ "$d/executions"
test "$(wc -l <"$d/executions")" = 4
printf 'PASS: reuse/invalidation, interrupted stage retention, and recovery\n'
