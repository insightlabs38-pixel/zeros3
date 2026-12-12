#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2271/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2271/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
test "$(git hash-object "$base/zeros3_df49_test.go")" = e279d3374cc7d25023d8604ea36b7d96c51bf6c5
test "$(git hash-object "$base/zeros3_df82_test.go")" = e181305c5ee25eb4f38c79a086da7fd448ff53db
test "$(git hash-object "$base/zeros3_df83_test.go")" = b0e599c8e911c38a6994d8f97b068caabf627189
test "$(git hash-object "$base/zeros3_df83_bench_test.go")" = 82fe930d2ae5f0ec4aa429ad97ffa88f108ed48d
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2271/src/; done
rm -f ma2271/src/zeros3.go
cp "$base/zeros3.go" ma2271/src/
python3 ma2271/generate.py ma2271/src/zeros3.go
cp ma2271/ma2271_test.go ma2271/src/
gofmt -w ma2271/src/ma2271_test.go
python3 ma2269/fixtures.py "$PWD/ma2271/tmp/fixtures" >ma2271/raw/fixture-sha256.log
cd ma2271/src
export MA2271_CORPUS="$PWD/../tmp/fixtures"
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2271_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run '^TestMA2271ActualSimilarityIndexBuild$' -count=1 -timeout=240s
printf '0\n' >../run.exit
