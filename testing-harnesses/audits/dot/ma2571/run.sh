#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2571/run.exit ]||exit 0
test "$(cat ma2557/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2571/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2557/src/zeros3.go)" = 05ce0611f0a716bbca4ccc47e56c85018b07fe5c
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2571/generate.py ma2557/src/zeros3.go ma2571/src/zeros3.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2571/src/;done
cp ma2571/ma2571_test.go ma2571/src/
gofmt -w ma2571/src/{zeros3.go,ma2571*test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2571/src/{zeros3.go,ma2571_test.go});$GOMAXPROCS"
git hash-object ma2571/src/zeros3.go >ma2571/raw/engine.blob
(cd ma2571/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2571NativeOrdinalEncoding|TestDF87WholePlanCoversEveryReference|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF87WholeLogicalDamageEqualsIncumbent)$' -count=1 -timeout=240s)
(cd ma2571/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2571NativeOrdinalEncoding|TestDF87WholeLogicalDamageEqualsIncumbent)$' -count=1 -timeout=150s)
printf '0\n' >ma2571/run.exit
