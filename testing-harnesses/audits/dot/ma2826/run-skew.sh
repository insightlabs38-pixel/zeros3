#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock
flock -w 3600 9
test ! -f ma2826/skew.exit || exit 0
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test -x ma2826/tmp/runner
export GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB
export AUDIT_INPUT_KEY="$(sha256sum ma2826/tmp/runner ma2826/run-skew.sh recovery-pack-audit/run-pairs.sh)"
pair() {
 local i="$1"
 local -a arms=(stock indexed)
 if ((i%2));then arms=(indexed stock);fi
 for a in "${arms[@]}";do
  env MA2826_SHAPE=mostly-hot MA2826_PAIR="$i" MA2826_MODE="$a" ma2826/tmp/runner -test.v -test.run '^TestMA2826Costs$' -test.timeout=100s || return
 done
}
run_audit_pairs ma2826/raw 6 mostly-hot pair
printf '0\n' >ma2826/skew.exit
