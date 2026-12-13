#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr807/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr807/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export LR807_CURL="$r/lr737/fixture/curl-8.24.0.tar.gz"
export LR807_LIBARCHIVE="$r/lr803/fixture/libarchive-3.8.9.tar.gz"
sha256sum "$LR807_CURL" "$LR807_LIBARCHIVE" | sed "s|$r/||" >lr807/raw/fixture.sha256
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" lr807/src/;done
cp "$owner" lr807/src/zeros3.go
gofmt -w lr807/stage_pressure_test.go
cp lr807/stage_pressure_test.go lr807/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr807/src/{zeros3.go,stage_pressure_test.go,zeros3_test.go} lr807/raw/fixture.sha256);$GOMAXPROCS"
cd lr807/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR807RawStageForecastOnRepack$' -count=1 -timeout=190s
printf '0\n' >../run.exit
