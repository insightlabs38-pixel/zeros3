#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2552/run.exit ]||exit 0
test "$(cat lr747/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2552/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2552/generate.py "$base/zeros3.go" ma2552/src/zeros3.go ma2552/src/ma2552_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2552/src/;done
cp ma2552/ma2552_test.go ma2552/src/
gofmt -w ma2552/src/ma2552*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2552/src/{zeros3.go,ma2552_test.go,ma2552_stock_test.go});$GOMAXPROCS"
git hash-object ma2552/src/zeros3.go >ma2552/raw/engine.blob
(cd ma2552/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2552NativeOneUseRing|TestMA2552ReusedScheduleControl|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=180s)
test "$(grep -c 'MA2552 lane=' ma2552/raw/focus.log)" = 6
(cd ma2552/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2552NativeOneUseRing|TestDF87WholeLogicalDamageEqualsIncumbent)$' -count=1 -timeout=200s)
printf '0\n' >ma2552/run.exit
