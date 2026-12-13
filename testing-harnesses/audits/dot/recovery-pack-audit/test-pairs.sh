#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
. ./run-phase.sh
. ./run-pairs.sh
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
pair() {
    local i="$1"
    echo "owner $i"
    echo "$i" >>"$work/calls"
    if [[ "$i" == 1 && ! -e "$work/recover" ]]; then return 17; fi
    echo "candidate $i"
}
export AUDIT_INPUT_KEY=test-unchanged-input
if run_audit_pairs "$work/results" 4 holdout pair; then exit 1; fi
test ! -e "$work/results/holdout.log"
test -f "$work/results/holdout.000.log"
test ! -e "$work/results/holdout.001.log"
touch "$work/recover"
run_audit_pairs "$work/results" 4 holdout pair
test "$(cat "$work/calls")" = "$(printf '0\n1\n1\n2\n3')"
test "$(wc -l <"$work/results/holdout.log")" -eq 8
export AUDIT_INPUT_KEY=test-changed-fixture
run_audit_pairs "$work/results" 4 holdout pair
test "$(tail -4 "$work/calls")" = "$(printf '0\n1\n2\n3')"
printf 'Completed pairs reused; partial pair retried; provenance changes invalidate reuse.\n'
