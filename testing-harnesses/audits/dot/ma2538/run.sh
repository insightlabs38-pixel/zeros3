#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2538/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2538/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2527/src/zeros3.go)" = a59582f6b3b7ef0dcf1209542c705f9ea1554913
python3 ma2538/generate.py ma2527/src/zeros3.go ma2538/src/zeros3.go ma2538/src/ma2538_stock_test.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2538/src/;done
cp ma2538/ma2538_test.go ma2538/src/
gofmt -w ma2538/src/ma2538*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2538/src/{zeros3.go,ma2538_test.go,ma2538_stock_test.go});$GOMAXPROCS"
git hash-object ma2538/src/zeros3.go >ma2538/raw/engine.blob
(cd ma2538/src;run_phase focus ../raw/focus.log go test -short -v -benchtime=55ms -run '^(TestMA2538ExactDescribeForms|TestDF86ReplicationWindowsOverlap|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=120s)
test "$(grep -c 'MA2538 lane=' ma2538/raw/focus.log)" = 18
(cd ma2538/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestDF86ReplicationWindowsOverlap|TestDF86DirSyncFailuresMatchPerFile)$' -count=1 -timeout=110s)
printf '0\n' >ma2538/run.exit
