#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..360};do
 if [[ -f ma2765/run.exit ]] || grep -q 'phase .* exited' ma2765/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2400 9
test ! -f ma2769/run.exit || exit 0
test "$(cat ma2764/run.exit)" = 0
. ./run-tools/run_phase.sh
export TMPDIR="$r/ma2769" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB
sha256sum ma2764/tmp/runner >ma2769/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2769/raw/runner.sha256 ma2764/raw/paired.log.paired.sha256 ma2769/run.sh)"
run_phase paired ma2769/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 2); arms=(stock both placebo)
 for shape in tiny wide default;do
  for k in {0..11};do
   for off in "${order[@]}";do
    if ((k%2==0));then i=$(((k+off)%3));else i=$(((k+3-off)%3));fi
    env MA2764_SHAPE="$shape" MA2764_MODE="${arms[i]}" MA2764_PAIR="$k" ma2764/tmp/runner -test.v -test.run "^TestMA2764ReloadSealedGroups$" -test.timeout=140s
   done
  done
 done'
printf '0\n' >ma2769/run.exit
