#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2534/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2534/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2534_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
sha256sum -c ma2534/fixtures.sha256
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2534/src/;done
rm -f ma2534/src/zeros3.go
cp ma2508/tmp/base/zeros3.go ma2534/src/zeros3.go
cp ma2534/ma2534_test.go ma2534/src/
gofmt -w ma2534/src/ma2534_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2534/src/ma2534_test.go ma2534/fixtures.sha256);$GOMAXPROCS"
(cd ma2534/src;run_phase native ../raw/native.log go test -short -v -run '^TestMA2534OneRoundGzipClient$' -count=1 -timeout=160s)
test "$(grep -c 'MA2534 lane=' ma2534/raw/native.log)" = 36
printf '0\n' >ma2534/run.exit
