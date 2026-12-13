#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2594/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2594/original/zeros3.go)" = 0b4f492d5256244f055a486042683f6c25ee899b
test "$(git hash-object ma2594/original/zeros3_df88_test.go)" = 0eb59aed7765bc4b09da30550d16ff9a62d55456
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2594/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2594/src/;done
cp ma2594/original/{zeros3.go,zeros3_df88_test.go} ma2594/ma2594_test.go ma2594/src/
gofmt -w ma2594/src/ma2594_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2594/src/{zeros3.go,zeros3_df88_test.go,ma2594_test.go});$GOMAXPROCS"
cd ma2594/src
baseline(){
 local rc=0
 go test -short -v -run '^(TestMA2594SameETagAmbiguousDirectoryCommit|TestDF88DirSyncAmbiguousCommit)$' -count=2 -timeout=225s || rc=$?
 printf 'MA2594 test_exit=%d\n' "$rc"
}
run_phase baseline ../raw/baseline.log baseline
test "$(grep -c 'MA2594 mode=' ../raw/baseline.log)" = 12
printf '0\n' >../run.exit
