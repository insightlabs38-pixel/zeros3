#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2684/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
base="$r/ma2508/tmp/base"; original="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$original")" = fdb3c553890488ad1c9da2f38c94a96513e60944
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2684/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2684/src/;done
rm -- ma2684/src/zeros3_test.go; cp ma2667/stage/root-zeros3_test.go ma2684/src/zeros3_test.go
test "$(git hash-object ma2684/src/zeros3_test.go)" = e3c95486192ec14bcd7a920bb70e0d43c0e1af2d
python3 ma2684/generate.py "$original" ma2684/src/zeros3.go ma2684/stock_digest_test.go
gofmt -w ma2684/{digest_scratch_test.go,stock_digest_test.go,src/zeros3.go}
cp ma2684/{digest_scratch_test.go,stock_digest_test.go} ma2684/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2684/src/zeros3.go || [[ $? == 1 ]]) >ma2684/projection-digest-scratch.patch
git hash-object ma2684/src/zeros3.go >ma2684/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2684/src/{zeros3.go,digest_scratch_test.go,stock_digest_test.go,zeros3_test.go});$GOMAXPROCS"
cd ma2684/src
tests='^(TestMA2684ProjectionDigestScratchMatchesOld|TestFB16ProjectionRandomized|TestFB16SignedProjectionReplication)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=130s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2684ProjectionDigest$' -benchmem -benchtime=75ms -count=5 -timeout=190s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=130s
printf '0\n' >../run.exit
