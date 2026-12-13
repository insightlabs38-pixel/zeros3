#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2572/run.exit ]||exit 0
test "$(cat lr752/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2572/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_MAINT_WORKERS=2
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2572/src/;done
cp "$base/zeros3.go" ma2572/src/
cp ma2572/ma2572_test.go ma2572/src/
gofmt -w ma2572/src/ma2572_test.go
here="$PWD"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2572/src/{zeros3.go,ma2572_test.go} lr752/tmp/cmake-4.2.3.tar.gz lr735/raw/archives.sha256 lr737/raw/archives.sha256);$GOMAXPROCS"
cd ma2572/src
MA2572_TRAIN="$here/lr752/tmp/cmake-4.2.3.tar.gz" MA2572_TARGET="$here/lr735/fixture/cmake-4.3.6.tar.gz" run_phase cmake ../raw/cmake.log go test -short -v -run '^TestMA2572NativePresetPackGrouping$' -count=1 -timeout=190s
MA2572_TRAIN="$here/lr735/fixture/curl-8.23.0.tar.gz" MA2572_TARGET="$here/lr735/fixture/curl-8.24.0.tar.gz" run_phase curl ../raw/curl.log go test -short -v -run '^TestMA2572NativePresetPackGrouping$' -count=1 -timeout=190s
test "$(grep -h -c 'MA2572 mode=' ../raw/{cmake,curl}.log|xargs)" = "8 8"
printf '0\n' >../run.exit
