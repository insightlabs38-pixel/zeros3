#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1846/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1846/src/; done
cp "$base/zeros3.go" ma1846/src/
python3 ma1836/generate.py ma1846/src/zeros3.go
python3 ma1837/generate.py ma1846/src/zeros3.go
python3 ma1845/generate.py ma1846/src/zeros3.go
cp ma1846/ma1846_test.go ma1846/src/
gofmt -w ma1846/src/{zeros3.go,ma1846_test.go}
cd ma1846/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1846_test.go);$GOMAXPROCS"
if [ ! -s ../tmp/analysis.test ];then rm -f ../raw/compile.log.compile.sha256;fi
run_phase compile ../raw/compile.log python3 ../../run-tools/time-command.py go test -c -o ../tmp/analysis.test .
run_phase benchmark ../raw/native.log env LR596_CORPUS="$PWD/../../ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/../tmp" ../tmp/analysis.test -test.short -test.v -test.run '^TestMA1846NativePresetCoverage$' -test.timeout 150s
test "$(grep -c 'MA1846 row' ../raw/native.log)" = 24
printf '0\n' >../run.exit
