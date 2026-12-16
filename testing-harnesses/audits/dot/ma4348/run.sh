#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma4348/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false" GO111MODULE=off
mkdir -p ma4348/{src,raw}
cp ma4348/directory_test.go.template ma4348/src/directory_test.go
cd ma4348/src
gofmt -w directory_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum directory_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -count=1 -timeout=120s
run_phase race ../raw/race.log go test -race -v -count=1 -timeout=160s
for p in focus race;do
 grep -q 'MA4348 exact directory entry names types and ordering' "../raw/$p.log"
 test "$(grep -c 'MA4348 scan ' "../raw/$p.log")" = 60
done
printf '0\n' >../run.exit
