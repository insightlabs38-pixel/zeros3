#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2546/run.exit ]||exit 0
for stage in 2538 2539 2542;do test "$(cat ma$stage/run.exit)" = 0;done
base="$PWD/ma2508/tmp/base"
sealed="$PWD/ma2527/src/zeros3.go"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(git hash-object "$sealed")" = a59582f6b3b7ef0dcf1209542c705f9ea1554913
sha256sum -c ma2542/fixtures.sha256
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2546/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2542_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
python3 ma2538/generate.py "$sealed" ma2546/tmp/dispatch.go ma2546/tmp/old-dispatch.go
python3 ma2539/generate.py ma2546/tmp/dispatch.go ma2546/tmp/roster.go ma2546/tmp/old-roster.go
python3 ma2542/generate.py ma2546/tmp/roster.go ma2546/src/zeros3.go ma2546/src/ma2542_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2546/src/;done
cp ma2546/ma2546_test.go ma2546/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2546/src/{zeros3.go,ma2546_test.go,ma2542_stock_test.go});$GOMAXPROCS"
git hash-object ma2546/src/zeros3.go >ma2546/raw/engine.blob
(cd ma2546/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2542NativeNormalize|TestDF86DirSyncWindowsMatchPerFile|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack|TestAuthorityClosureSyncExport|TestDF87WholeLogicalDamageEqualsIncumbent)$' -count=1 -timeout=160s)
(cd ma2546/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2542NativeNormalize|TestDF86DirSyncWindowsMatchPerFile|TestDF86ReplicationWindowsOverlap)$' -count=1 -timeout=140s)
printf '0\n' >ma2546/run.exit
