#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2639/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2639/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2639/src/;done
test "$(cat ma2636/run.exit)" = 0
python3 ma2639/patch.py ma2626/src/zeros3.go ma2639/src/zeros3.go probe
cp ma2601/original/zeros3_df88_test.go ma2639/ma2639_test.go ma2639/src/
gofmt -w ma2639/src/{zeros3,ma2639_test}.go
git hash-object ma2639/src/zeros3.go >ma2639/raw/engine.blob
export MA2639_curl="$PWD/lr735/fixture/curl-8.24.0.tar.gz"
export MA2639_cmake="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2639/src/{zeros3,zeros3_df88_test,ma2639_test}.go "$MA2639_curl" "$MA2639_cmake");$GOMAXPROCS"
cd ma2639/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2639SignedCommitEnvelopeReuse|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack)$' -count=1 -timeout=225s
test "$(grep -c 'MA2639 .*rep=' ../raw/focus.log)" = 42
printf '0\n' >../run.exit
