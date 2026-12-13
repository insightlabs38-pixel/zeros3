#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2642/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2642/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2642/src/;done
cp ma2601/original/zeros3.go ma2601/original/zeros3_df88_test.go ma2642/ma2642_test.go ma2642/src/
gofmt -w ma2642/src/ma2642_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2642/src/{zeros3,zeros3_df88_test,ma2642_test}.go);$GOMAXPROCS"
cd ma2642/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2642DiscoveryFailuresChooseOrdinaryPUT$' -count=2 -timeout=205s
test "$(grep -c 'MA2642 lane=' ../raw/focus.log)" = 10
printf '0\n' >../run.exit
