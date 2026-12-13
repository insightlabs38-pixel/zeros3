#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2554/run.exit ]||exit 0
test "$(cat lr748/run.exit)" = 0
test "$(cat ma2552/run.exit)" = 0
test "$(git hash-object ma2552/src/zeros3.go)" = a881de30113666bb323bb982d11eef4a54589794
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2554/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2554/generate.py ma2552/src/zeros3.go ma2554/src/zeros3.go ma2554/src/ma2554_stock_test.go "$base/zeros3.go"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2554/src/;done
cp ma2554/ma2554_test.go ma2554/src/
gofmt -w ma2554/src/ma2554*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2554/src/{zeros3.go,ma2554_test.go,ma2554_stock_test.go});$GOMAXPROCS"
git hash-object ma2554/src/zeros3.go >ma2554/raw/engine.blob
(cd ma2554/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2554SparseReuseThroughRing|TestMA2554DenseFallback|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=180s)
test "$(grep -c 'MA2554 lane=' ma2554/raw/focus.log)" = 4
(cd ma2554/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2554SparseReuseThroughRing|TestDF87WholeLogicalDamageEqualsIncumbent)$' -count=1 -timeout=200s)
printf '0\n' >ma2554/run.exit
