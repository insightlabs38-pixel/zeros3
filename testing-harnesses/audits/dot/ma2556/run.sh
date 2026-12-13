#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2556/run.exit ]||exit 0
test "$(cat ma2551/run.exit)" = 0
test "$(cat ma2552/run.exit)" = 0
test "$(git hash-object ma2551/src/zeros3.go)" = 6aa9d83947dd94ab0f7fc21eda5a1242f9b3fc78
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2556/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
python3 ma2552/generate.py ma2551/src/zeros3.go ma2556/src/zeros3.go ma2556/src/ma2552_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2556/src/;done
cp ma2556/ma2556_test.go ma2548/ma2548_test.go ma2556/src/
export MA2548_STORE="$(realpath -e -- "$(cat ma2498/tmp/fixture.path)")"
case "$MA2548_STORE" in "$PWD"/ma2498/tmp/store.*) ;; *) exit 2;; esac
test -d "$MA2548_STORE"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2556/src/{zeros3.go,ma2556_test.go,ma2548_test.go,ma2552_stock_test.go});$GOMAXPROCS"
git hash-object ma2556/src/zeros3.go >ma2556/raw/engine.blob
(cd ma2556/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2552NativeOneUseRing|TestMA2548CleanFixtureMembership|TestMA2548MaskBoundary|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF86ReplicationWindowsOverlap|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=175s)
(cd ma2556/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2552NativeOneUseRing|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=180s)
printf '0\n' >ma2556/run.exit
