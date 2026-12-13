#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test ! -f ma2661/run.exit || exit 0
base="$r/ma2508/tmp/base"; original="$r/ma2658/src/zeros3.go"
test "$(git hash-object "$original")" = 344741835c6bc6940fc14c92275758a88a195155
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2661/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2659_ARCHIVE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2661/src/;done
gofmt -w ma2661/{e2e_test.go,known_count_test.go}
cp ma2661/{e2e_test.go,known_count_test.go} ma2661/src/
python3 ma2661/generate.py "$original" ma2661/src/zeros3.go
gofmt -w ma2661/src/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2661/src/zeros3.go || [[ $? == 1 ]]) >ma2661/source-identity-wave-experiment.patch
git hash-object ma2661/src/zeros3.go >ma2661/raw/engine.blob
sha256sum "$MA2659_ARCHIVE"|sed 's_  .*/_  _' >ma2661/raw/fixture.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2661/src/{zeros3.go,e2e_test.go,known_count_test.go} ma2661/raw/fixture.sha256);$GOMAXPROCS"
cd ma2661/src
tests='^(TestMA2661NativeIdentityWidthFromChangedSubset|TestMA2661SelectiveSourceWaveNativePublication|TestMA2659NativeProjectionReportsKnownEmptyCount|TestDF86ReplicationWindowsOverlap)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=2 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=190s
printf '0\n' >../run.exit
