#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test ! -f ma2660/run.exit || exit 0
base="$root/ma2508/tmp/base"; original="$root/ma2658/src/zeros3.go"
test "$(git hash-object "$original")" = 344741835c6bc6940fc14c92275758a88a195155
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$root/ma2660/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
gofmt -w ma2660/point_scan_test.go
for arm in control src;do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2660/$arm/";done
 cp ma2660/point_scan_test.go "ma2660/$arm/"
 cp ma2587/ma2587_test.go "ma2660/$arm/"
done
cp "$original" ma2660/control/zeros3.go
python3 ma2660/generate.py "$original" ma2660/src/zeros3.go
gofmt -w ma2660/src/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2660/src/zeros3.go || [[ $? == 1 ]]) >ma2660/point-preflight-scan.patch
git hash-object ma2660/src/zeros3.go >ma2660/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2660/src/{zeros3.go,point_scan_test.go,ma2587_test.go} "$original");$GOMAXPROCS"
(cd ma2660/control;run_phase control ../raw/control.log env MA2660_ARM=control go test -short -v -run '^TestMA2660PointScanRejectsSizeDriftBeforeUpload$' -count=2 -timeout=80s)
cd ma2660/src
tests='^(TestMA2660PointScanRejectsSizeDriftBeforeUpload|TestMA2587ProvisionalSourceSizeBoundsScan|TestDF86DirSyncWindowsMatchPerFile)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=2 -timeout=90s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=100s
printf '0\n' >../run.exit
