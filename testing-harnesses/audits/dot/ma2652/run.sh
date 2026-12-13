#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2652/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2652/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2652/src/;done
test "$(cat ma2651/run.exit)" = 0
test "$(cat ma2648/run.exit)" = 0
python3 ma2652/patch.py ma2651/src/zeros3.go ma2652/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2652/ma2652_test.go ma2652/src/
gofmt -w ma2652/src/{zeros3,ma2652_test}.go
git hash-object ma2652/src/zeros3.go >ma2652/raw/engine.blob
export MA2652_ARCHIVE="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2652/src/{zeros3,zeros3_df88_test,ma2652_test}.go "$MA2652_ARCHIVE");$GOMAXPROCS"
cd ma2652/src
t='^(TestMA2651SharedSourceRostersFitRealCap|TestMA2651SmallAliasedSourceReplicationExact|TestMA2651TinySourcesKeepOrdinaryDescribe)$'
run_phase focus ../raw/focus.log go test -short -v -run "$t" -count=1 -timeout=235s
run_phase race ../raw/race.log go test -race -short -v -run "$t" -count=1 -timeout=245s
printf '0\n' >../run.exit
