#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/lr557/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA1643_PROFILE_DIR="$TMPDIR"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr557/src/;done
if [ -L lr557/src/zeros3.go ]; then unlink lr557/src/zeros3.go; fi
test "$(cat ma1646/run.exit)" = 0
cp "$base/zeros3.go" lr557/src/
test "$(wc -l <lr557/raw/input.log)" = 5
gofmt -w lr557/src/zeros3.go
cp lr557/lr557_test.go lr557/src/
python3 run-tools/extract-signed-fixture.py "$base" lr557/src/audit_fixture_test.go
gofmt -w lr557/src/audit_fixture_test.go
cd lr557/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go lr557_test.go audit_fixture_test.go);$GOMAXPROCS;$GOGC"
if [ ! -s ../tmp/analysis.test ];then rm -f ../raw/compile.log.compile.sha256;fi
run_phase compile ../raw/compile.log python3 ../../run-tools/time-command.py go test -c -o ../tmp/analysis.test zeros3.go lr557_test.go audit_fixture_test.go
run_phase profile ../raw/native.log ../tmp/analysis.test -test.short -test.v -test.run '^TestLR557EpochPackDescriptorPressure$' -test.timeout 120s
test "$(grep -c 'LR557 row' ../raw/native.log)" = 4
printf '0\n' >../run.exit
