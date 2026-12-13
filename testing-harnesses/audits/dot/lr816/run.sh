#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2775/run.exit ]] || grep -q 'phase .* exited' ma2775/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr816/run.exit || exit 0
test "$(cat ma2772/run.exit)" = 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOGC=72
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr816/measure_nested_crc.go ma2772/raw/frozen-group.sha256 ma2761/raw/input-group-inventory.txt ma2755/raw/expected-inventories.sha256);$GOMAXPROCS"
run_phase build lr816/raw/build.log go build -o lr816/tmp/measure lr816/measure_nested_crc.go
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum lr816/tmp/measure lr816/run.sh)"
run_phase crc-cost lr816/raw/checksums.json timeout 100s lr816/tmp/measure \
 short=ma2761/tmp/fixture/bodies/groups release=ma2755/tmp/fixture-release/store/bodies/groups \
 history=ma2772/tmp/fixture/bodies/groups
printf '0\n' >lr816/run.exit
