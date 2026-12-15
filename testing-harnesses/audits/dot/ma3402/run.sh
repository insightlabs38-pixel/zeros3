#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3402/run.exit || exit 0
test "$(cat ma3382/run.exit)" = 0
. ./run-tools/run_phase.sh
mkdir -p ma3402/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3402/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
cd ma3382/upstream
test "$(git hash-object zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../owner-root.json zeros3.go);bounded-suffix-stock"
run_phase repeat ../../ma3402/raw/repeat.log bash -ec '
  run_out="$(mktemp)"
  trap "rm -f -- \"$run_out\"" EXIT
  for workers in 1 2; do
     printf "Stock GOMAXPROCS=%s\n" "$workers"
     result=0
     GOMAXPROCS="$workers" go test -short -v -run "^TestDF104DebtCheckpoint$/^bounded_suffix$" -count=24 -timeout=150s >"$run_out" 2>&1 || result=$?
     cat "$run_out"
     all=$(grep -Ec "^--- (PASS|FAIL): TestDF104DebtCheckpoint " "$run_out" || true)
     missed=$(grep -c "^--- FAIL: TestDF104DebtCheckpoint " "$run_out" || true)
     due=$(grep -Ec "round [0-9]+: suffix [0-9]+ bytes, checkpoint [0-9]+ bytes" "$run_out" || true)
     test "$all" = 24
     test "$missed" = "$due"
     case "$result" in 0) test "$missed" = 0;; 1) test "$missed" -gt 0;; *) exit "$result";; esac
     printf "MA3402 stock workers=%s tests=%s missed_scheduling_bound=%s\n" "$workers" "$all" "$missed"
  done
'
printf '0\n' >../../ma3402/run.exit
