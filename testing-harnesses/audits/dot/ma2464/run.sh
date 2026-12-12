#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2464/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2464/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2464/src/; done
rm -f ma2464/src/zeros3.go
cp "$base/zeros3.go" ma2464/src/
cp ma2464/ma2464_test.go ma2464/src/
python3 ma2464/generate.py ma2464/src/zeros3.go ma2464/tmp/zeros3.go
gofmt -w ma2464/src/{zeros3,ma2464_test}.go ma2464/tmp/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2464/tmp/zeros3.go || [[ $? == 1 ]]) >ma2464/df87-preview-bounded-read-window.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2464/df87-preview-bounded-read-window.patch
cmp "$tmp/zeros3.go" ma2464/tmp/zeros3.go
cd ma2464/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go ma2464_test.go);$GOMAXPROCS"
export LR631_CORPUS="$PWD/../../lr621/corpus"
(cd "$LR631_CORPUS"; sha256sum -c checks-2328.sha256)
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2464(WindowPlan|SerialAndParallelReports|FullVerify)$' -count=1 -timeout=185s
test "$(grep -c 'MA2464 native' ../raw/focus.log)" = 54
test "$(grep -c 'MA2464 full' ../raw/focus.log)" = 24
printf '0\n' >../run.exit
