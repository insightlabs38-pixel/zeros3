#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2576/run.exit ]||exit 0
test "$(cat lr752/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2576/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_MAINT_WORKERS=2
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2576/src/;done
python3 ma2576/generate.py "$base/zeros3.go" ma2576/src/zeros3.go ma2576/tmp/extracted.go
cp ma2576/ma2576_test.go ma2576/src/
gofmt -w ma2576/src/{zeros3.go,ma2576_test.go}
here="$PWD"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2576/src/{zeros3.go,ma2576_test.go} lr752/tmp/cmake-4.2.3.tar.gz lr735/raw/archives.sha256 lr737/raw/archives.sha256);$GOMAXPROCS"
cd ma2576/src
MA2576_TRAIN="$here/lr752/tmp/cmake-4.2.3.tar.gz" MA2576_TARGET="$here/lr735/fixture/cmake-4.3.6.tar.gz" run_phase cmake ../raw/cmake.log go test -short -v -run '^TestMA2576PresetWorkspaceNative$' -count=1 -timeout=190s
MA2576_TRAIN="$here/lr735/fixture/curl-8.23.0.tar.gz" MA2576_TARGET="$here/lr735/fixture/curl-8.24.0.tar.gz" run_phase curl ../raw/curl.log go test -short -v -run '^TestMA2576PresetWorkspaceNative$' -count=1 -timeout=190s
test "$(grep -h -c 'MA2576 arm=' ../raw/{cmake,curl}.log|xargs)" = "9 9"
printf '0\n' >../run.exit
