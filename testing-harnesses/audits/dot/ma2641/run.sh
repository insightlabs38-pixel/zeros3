#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2641/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2641/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2641/src/;done
test "$(cat ma2640/run.exit)" = 0
cp ma2640/src/zeros3.go ma2601/original/zeros3_df88_test.go ma2641/ma2641_test.go ma2641/src/
gofmt -w ma2641/src/ma2641_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2641/src/{zeros3,zeros3_df88_test,ma2641_test}.go);$GOMAXPROCS"
cd ma2641/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2641PlainFallbackSameEndpointReplay$' -count=1 -timeout=205s
test "$(grep -c 'MA2641 lane=' ../raw/focus.log)" = 3
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA2641PlainFallbackSameEndpointReplay$' -count=1 -timeout=205s
printf '0\n' >../run.exit
