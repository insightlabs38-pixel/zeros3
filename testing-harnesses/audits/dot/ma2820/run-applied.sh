#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"
exec 9>native-stage-0329.lock
flock -w 3600 9
. ./run-tools/run_phase.sh
export GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256
test "$(ma2820/tmp/runner -test.list '^TestMA2820Applied$')" = TestMA2820Applied
export AUDIT_INPUT_KEY="$(sha256sum ma2820/tmp/runner ma2777/raw/archive-input.sha256 ma2820/run-applied.sh)"
run_phase applied ma2820/raw/applied.log bash -c '
set -euo pipefail
for i in {0..5};do
 if ((i%2));then arms=(views stock);else arms=(stock views);fi
 for a in "${arms[@]}";do
  env MA2820_APPLY=1 MA2820_PAIR="$i" MA2820_MODE="$a" ma2820/tmp/runner -test.v -test.run "^TestMA2820Applied$" -test.timeout=100s
 done
done'
printf '0\n' >ma2820/applied.exit
