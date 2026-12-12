#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2461/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2461/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
if [ ! -s "$base/zeros3_df87_test.go" ]; then
 python3 run-tools/restore-pinned-root.py ma2452/root-manifest.json "$base"
fi
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2461/src/; done
rm -f ma2461/src/zeros3.go
cp "$base/zeros3.go" ma2461/src/
cp ma2461/ma2461_test.go ma2461/src/
cp ma2460/ma2460_test.go ma2461/src/
sed -i "s/ma2460Stock/ma2461Stock/g; /func TestMA2460ExactPlans/,$ d" ma2461/src/ma2460_test.go
sed -i '/"reflect"/d; /"testing"/d' ma2461/src/ma2460_test.go
python3 ma2461/generate.py ma2461/src/zeros3.go ma2461/tmp/zeros3.go ma2461/src/stock_whole_plan_test.go
gofmt -w ma2461/src/{zeros3,stock_whole_plan_test,ma2461_test,ma2460_test}.go ma2461/tmp/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2461/tmp/zeros3.go || [[ $? == 1 ]]) >ma2461/df87-preview-typed-bounded-heap.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2461/df87-preview-typed-bounded-heap.patch
cmp "$tmp/zeros3.go" ma2461/tmp/zeros3.go
cd ma2461/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go stock_whole_plan_test.go ma2461_test.go ma2460_test.go);$GOMAXPROCS"
export LR631_CORPUS="$PWD/../../lr621/corpus"
(cd "$LR631_CORPUS"; sha256sum -c checks-2328.sha256)
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2461(SamePlan|FullVerify)$' -count=1 -timeout=190s
run_phase bench ../raw/bench.log go test -short -v -benchtime=100ms -run '^TestMA2461PairedPlans$' -count=1 -timeout=175s
test "$(grep -c 'MA2461 method' ../raw/bench.log)" = 54
test "$(grep -c 'MA2461 full' ../raw/focus.log)" = 24
printf '0\n' >../run.exit
