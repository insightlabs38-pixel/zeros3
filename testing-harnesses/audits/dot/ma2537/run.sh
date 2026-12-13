#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2537/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2537/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2537_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2522/src/zeros3.go)" = b9a89880123e8d6289be55a0431a5e74e089bc93
sha256sum -c ma2537/fixtures.sha256
cp ma2522/src/zeros3.go ma2537/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2537/src/;done
cp ma2537/ma2537_test.go ma2537/src/
gofmt -w ma2537/src/ma2537_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2537/src/{zeros3.go,ma2537_test.go} ma2537/fixtures.sha256);$GOMAXPROCS"
git hash-object ma2537/src/zeros3.go >ma2537/raw/engine.blob
(cd ma2537/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2537FullReplicationWithOneRoundCoding)$' -count=1 -timeout=160s)
test "$(grep -c "MA2537 lane=" ma2537/raw/focus.log)" = 72
printf '0\n' >ma2537/run.exit
