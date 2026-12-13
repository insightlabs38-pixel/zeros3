#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2659/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2659/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2659/src/;done
test "$(cat ma2646/run.exit)" = 0
python3 ma2659/patch.py ma2646/src/zeros3.go ma2659/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2659/ma2659_test.go ma2659/src/
gofmt -w ma2659/src/{zeros3,ma2659_test}.go
git hash-object ma2659/src/zeros3.go >ma2659/raw/engine.blob
export MA2659_ARCHIVE="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2659/src/{zeros3,zeros3_df88_test,ma2659_test}.go "$MA2659_ARCHIVE");$GOMAXPROCS"
cd ma2659/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2659IdentityFirstPricesWarmRerunsAndRejectsSourceDrift|TestMA2659NativeProjectionReportsKnownEmptyCount)$' -count=1 -timeout=205s
test "$(grep -c 'MA2659 scene=' ../raw/focus.log)" = 4
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2659IdentityFirstPricesWarmRerunsAndRejectsSourceDrift|TestMA2659NativeProjectionReportsKnownEmptyCount)$' -count=1 -timeout=225s
printf '0\n' >../run.exit
