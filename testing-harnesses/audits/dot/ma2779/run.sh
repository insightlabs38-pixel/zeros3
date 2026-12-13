#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..390};do
 if [[ -f ma2777/run.exit ]] || grep -q 'phase .* exited' ma2777/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2600 9
test ! -f ma2779/run.exit || exit 0
test "$(cat ma2776/run.exit)" = 0
. ./run-tools/run_phase.sh
export TMPDIR="$r/ma2779" PATH="$d/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB
export MA2772_FIXTURE="$r/ma2761/tmp/fixture" MA2766_RELEASE="$r/ma2755/tmp/fixture-release/store"
sha256sum -c ma2776/raw/runner.sha256 >ma2779/raw/runner-check.log
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2776/raw/runner.sha256 ma2761/raw/input-group-inventory.txt ma2755/raw/expected-inventories.sha256 ma2779/run.sh)"
run_phase paired ma2779/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 3 2); arms=(owner placebo extent both)
 for shape in short release;do
  for k in {0..11};do
   for off in "${order[@]}";do
    a="${arms[$(((k+off)%4))]}"; b="$a"
    if [[ "$a" == placebo ]];then b=owner;fi
    if [[ "$shape" == short ]];then
     env MA2766_MODE="$a" MA2772_PAIR="$k" "ma2776/tmp/$b-runner" -test.v -test.run "^TestMA2772WholeVerifyHistory$" -test.timeout=150s
    else
     env MA2766_SHAPE=release MA2766_MODE="$a" MA2766_FIXTURE="$MA2766_RELEASE" MA2766_PAIR="$k" "ma2776/tmp/$b-runner" -test.v -test.run "^TestMA2766VerifyGroupedExtents$" -test.timeout=150s
    fi
   done
  done
 done'
printf '0\n' >ma2779/run.exit
