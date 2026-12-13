#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2566/run.exit ]||exit 0
test "$(cat ma2556/run.exit)" = 0
test "$(cat ma2561/run.exit)" = 0
test "$(cat ma2562/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2566/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2557/src/zeros3.go)" = 05ce0611f0a716bbca4ccc47e56c85018b07fe5c
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2566/generate.py ma2557/src/zeros3.go ma2566/src/zeros3.go ma2566/src/ma2566_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2566/src/;done
cp ma2566/ma2566_test.go ma2566/src/
gofmt -w ma2566/src/{zeros3.go,ma2566*test.go}
export MA2566_STORE="$(realpath -e -- "$(cat ma2498/tmp/fixture.path)")"
case "$MA2566_STORE" in "$PWD"/ma2498/tmp/store.*) ;; *) exit 2;; esac
test -d "$MA2566_STORE"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2566/src/{zeros3.go,ma2566_test.go,ma2566_stock_test.go});$GOMAXPROCS"
git hash-object ma2566/src/zeros3.go >ma2566/raw/engine.blob
(cd ma2566/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2566ExistingNativeFixture|TestMA2566RepresentationJobReportIdentity|TestMA2566ListingFailure|TestP1C_TierMoveCarriesInlineManifests|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=225s)
(cd ma2566/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2566RepresentationJobReportIdentity|TestMA2566ListingFailure|TestP1C_TierMoveCarriesInlineManifests|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=150s)
printf '0\n' >ma2566/run.exit
