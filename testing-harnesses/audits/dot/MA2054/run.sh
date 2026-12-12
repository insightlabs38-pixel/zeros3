#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2054/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2054/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2054/src/; done
rm -f ma2054/src/zeros3.go
cp "$base/zeros3.go" ma2054/src/
python3 ma2054/generate.py ma2054/src/zeros3.go
cp ma2054/ma2054_test.go ma2054/src/
cp lr651/src/lr651_test.go lr651/src/lr651_match_test.go ma2054/src/
gofmt -w ma2054/src/ma2054_test.go
cd ma2054/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2054_test.go lr651_test.go lr651_match_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run '^TestMA2054(FusedShiftPrograms|ProgramPairExact)$' -count=1 -timeout=160s
test "$(grep -c 'MA2054 row' ../raw/native.log)" = 81
printf '0\n' >../run.exit
