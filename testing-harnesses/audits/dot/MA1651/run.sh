#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1651/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA1643_PROFILE_DIR="$TMPDIR"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma1651/src/;done
if [ -L ma1651/src/zeros3.go ]; then unlink ma1651/src/zeros3.go; fi
cp "$base/zeros3.go" ma1651/src/
python3 ma1648/generate.py ma1651/src/zeros3.go
gofmt -w ma1651/src/zeros3.go
cp ma1651/ma1651_test.go ma1651/src/
cd ma1651/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1651_test.go);$GOMAXPROCS;$GOGC"
if [ ! -s ../tmp/analysis.test ];then rm -f ../raw/compile.log.compile.sha256;fi
run_phase compile ../raw/compile.log go test -c -o ../tmp/analysis.test
run_phase profile ../raw/native.log ../tmp/analysis.test -test.short -test.v -test.run '^TestMA1651TransactionCacheControl$' -test.timeout 120s
test "$(grep -c 'MA1651 row' ../raw/native.log)" = 84
printf '0\n' >../run.exit
