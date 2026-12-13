#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2539/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2539/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2539_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
test "$(cat ma2538/run.exit)" = 0
sha256sum -c ma2539/fixtures.sha256
test "$(git hash-object ma2538/src/zeros3.go)" = 38b1b9cafbe3a60fbc7dcbfd4ae9fd73798a56c3
python3 ma2539/generate.py ma2538/src/zeros3.go ma2539/src/zeros3.go ma2539/src/ma2539_stock_test.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2539/src/;done
cp ma2539/ma2539_test.go ma2539/src/
gofmt -w ma2539/src/ma2539*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2539/src/{zeros3.go,ma2539_test.go,ma2539_stock_test.go});$GOMAXPROCS"
git hash-object ma2539/src/zeros3.go >ma2539/raw/engine.blob
(cd ma2539/src;run_phase focus ../raw/focus.log go test -short -v -benchtime=55ms -run '^(TestMA2539SingleRosterExact|TestAuthorityClosureSyncExport|TestDF86ReplicationWindowsOverlap|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=120s)
test "$(grep -c 'MA2539 lane=' ma2539/raw/focus.log)" = 36
(cd ma2539/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestDF86ReplicationWindowsOverlap|TestDF86DirSyncFailuresMatchPerFile)$' -count=1 -timeout=110s)
printf '0\n' >ma2539/run.exit
