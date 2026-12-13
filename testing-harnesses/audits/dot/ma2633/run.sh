#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2633/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2633/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2633/src/;done
cp ma2601/original/zeros3.go ma2601/original/zeros3_df88_test.go ma2633/ma2633_test.go ma2633/src/
gofmt -w ma2633/src/ma2633_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2633/src/{zeros3.go,zeros3_df88_test.go,ma2633_test.go});$GOMAXPROCS"
cd ma2633/src
baseline(){
 local rc=0
 go test -short -v -run '^(TestMA2633NamespaceLostAcknowledgement|TestDF86ReplicationWindowsOverlap)$' -count=2 -timeout=225s || rc=$?
 printf 'MA2633 test_exit=%d\n' "$rc"
}
run_phase baseline ../raw/baseline.log baseline
test "$(grep -c 'MA2633 lane=' ../raw/baseline.log)" = 4
printf '0\n' >../run.exit
