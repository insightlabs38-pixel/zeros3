#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr788/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr788/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr788/src/;done
export LR788_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz" LR788_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
cp "$source" lr788/src/zeros3.go
gofmt -w lr788/pack_locality_test.go
cp lr788/pack_locality_test.go lr788/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr788/src/{zeros3.go,pack_locality_test.go} "$LR788_CURL" "$LR788_CMAKE");$GOMAXPROCS"
cd lr788/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR788ExactLocalPackRanges$' -count=1 -timeout=230s
run_phase race ../raw/race.log go test -race -short -v -run '^TestLR788ExactLocalPackRanges$' -count=1 -timeout=230s
printf '0\n' >../run.exit
