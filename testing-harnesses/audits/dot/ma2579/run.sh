#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2579/run.exit ]||exit 0
test "$(cat ma2557/run.exit)" = 0
test "$(cat ma2571/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2579/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2571/src/zeros3.go)" = 1c581fab519c11a9eb11af29e642c5edcc87d040
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2579/generate.py ma2571/src/zeros3.go ma2579/src/zeros3.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2579/src/;done
cp ma2579/ma2579_test.go ma2579/src/
gofmt -w ma2579/src/{zeros3.go,ma2579*test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2579/src/{zeros3.go,ma2579_test.go});$GOMAXPROCS"
git hash-object ma2579/src/zeros3.go >ma2579/raw/engine.blob
(cd ma2579/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2579NativeNarrowMembers|TestDF87WholePlanCoversEveryReference|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF87WholeLogicalDamageEqualsIncumbent)$' -count=1 -timeout=240s)
(cd ma2579/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2579NativeNarrowMembers|TestDF87WholeLogicalDamageEqualsIncumbent)$' -count=1 -timeout=150s)
printf '0\n' >ma2579/run.exit
