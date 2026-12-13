#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2561/run.exit ]||exit 0
test "$(cat ma2556/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2561/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2556/src/zeros3.go)" = 00f4d1fcfae2e01caf588745fb57cd4e46e6c368
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2561/generate.py ma2556/src/zeros3.go ma2561/src/zeros3.go ma2561/src/ma2561_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2561/src/;done
cp ma2561/ma2561_test.go ma2561/src/
gofmt -w ma2561/src/ma2561*test.go
export MA2561_STORE="$(realpath -e -- "$(cat ma2498/tmp/fixture.path)")"
case "$MA2561_STORE" in "$PWD"/ma2498/tmp/store.*) ;; *) exit 2;; esac
test -d "$MA2561_STORE"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2561/src/{zeros3.go,ma2561_test.go,ma2561_stock_test.go});$GOMAXPROCS"
git hash-object ma2561/src/zeros3.go >ma2561/raw/engine.blob
(cd ma2561/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2561ExistingNativeFixture|TestMA2561IndexesStayAvailable|TestP1C_TierMoveCarriesInlineManifests|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=240s)
(cd ma2561/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2561IndexesStayAvailable|TestP1C_TierMoveCarriesInlineManifests|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=150s)
printf '0\n' >ma2561/run.exit
