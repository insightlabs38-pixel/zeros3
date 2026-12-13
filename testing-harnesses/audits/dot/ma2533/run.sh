#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2533/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2533/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2533_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
sha256sum -c ma2533/fixtures.sha256
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2533/src/;done
rm -f ma2533/src/zeros3.go
cp ma2508/tmp/base/zeros3.go ma2533/src/zeros3.go
cp ma2533/ma2533_test.go ma2533/src/
gofmt -w ma2533/src/ma2533_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2533/src/ma2533_test.go ma2533/fixtures.sha256);$GOMAXPROCS"
(cd ma2533/src;run_phase native ../raw/native.log go test -short -v -run '^TestMA2533GenuineEnvelopes$' -benchtime=60ms -count=1 -timeout=160s)
test "$(grep -c 'MA2533 lane=' ma2533/raw/native.log)" = 4
printf '0\n' >ma2533/run.exit
