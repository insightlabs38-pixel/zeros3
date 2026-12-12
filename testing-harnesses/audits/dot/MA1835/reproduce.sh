#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1835/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1835/src/; done
cp "$base/zeros3.go" ma1835/src/
python3 ma1835/generate.py ma1835/src/zeros3.go
cp ma1835/ma1835_test.go ma1835/src/
gofmt -w ma1835/src/{zeros3.go,ma1835_test.go}
cd ma1835/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1835_test.go);$GOMAXPROCS"
if [ ! -s ../tmp/analysis.test ];then rm -f ../raw/compile.log.compile.sha256;fi
run_phase compile ../raw/compile.log python3 ../../run-tools/time-command.py go test -c -o ../tmp/analysis.test .
for lane in false true;do
 for round in 0 1 2;do
  run_phase "probe-$lane-$round" "../raw/probe-$lane-$round.log" env LR596_CORPUS="$PWD/../../ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/../tmp" ../tmp/analysis.test -test.short -test.v -test.run "^TestMA1835PlainCarryDecodeMemory$/^derived=$lane$/^rep=$round$" -test.timeout 90s
  test "$(grep -c 'MA1835 row' "../raw/probe-$lane-$round.log")" = 2
 done
done
cat ../raw/probe-*.log > ../raw/native.log
printf '0\n' >../run.exit
