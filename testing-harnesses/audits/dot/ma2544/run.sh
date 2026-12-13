#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2544/run.exit ]||exit 0
test "$(cat ma2543/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2544/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2544/generate.py "$base/zeros3.go" ma2544/src/zeros3.go ma2544/src/ma2544_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2544/src/;done
cp ma2544/ma2544_test.go ma2544/src/
gofmt -w ma2544/src/ma2544*test.go
export MA2544_STORE="$(realpath -e -- "$(cat ma2498/tmp/fixture.path)")"
case "$MA2544_STORE" in "$PWD"/ma2498/tmp/store.*) ;; *) exit 2;; esac
test -d "$MA2544_STORE"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2544/src/{zeros3.go,ma2544_test.go,ma2544_stock_test.go});$GOMAXPROCS"
git hash-object ma2544/src/zeros3.go >ma2544/raw/engine.blob
(cd ma2544/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2544ExistingNativeFixture|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=180s)
(cd ma2544/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=150s)
printf '0\n' >ma2544/run.exit
