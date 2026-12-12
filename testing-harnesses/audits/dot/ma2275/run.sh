#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2275/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma2275/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2275/src/; done
rm -f ma2275/src/zeros3.go
cp "$base/zeros3.go" ma2275/src/
python3 ma2275/generate.py ma2275/src/zeros3.go ma2275/src/ma2249_stock_test.go ma2275/src/ma2259_stock_test.go
cp ma2249/ma2249_test.go ma2259/ma2259_test.go ma2275/ma2275_test.go ma2275/src/
gofmt -w ma2275/src/{zeros3.go,ma2249_test.go,ma2249_stock_test.go,ma2259_test.go,ma2259_stock_test.go,ma2275_test.go}
cp ma2275/src/zeros3.go "$tmp/unstamped.go"
launcher="$(bash run-tools/pinned-producer-df82-83-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
ln -s "$launcher" "$tmp/producer-launcher"
(python3 ma2269/fixtures.py "$PWD/ma2275/tmp/fixtures" >ma2275/raw/fixture-sha256.log
cd ma2275/src
export MA2275_CORPUS="$PWD/../tmp/fixtures"; ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2275/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma2275/src/zeros3.go) <(normalize "$tmp/unstamped.go")
for name in zeros3.go; do
 (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2275/src/$name" || [[ $? == 1 ]])
done >ma2275/df82-83-gated-exact-sparse-sketch.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2275/df82-83-gated-exact-sparse-sketch.patch
for name in zeros3.go; do cmp "$tmp/$name" "ma2275/src/$name"; done
python3 ma2269/fixtures.py "$PWD/ma2275/tmp/fixtures" >ma2275/raw/fixture-sha256.log
cd ma2275/src
export MA2275_CORPUS="$PWD/../tmp/fixtures"
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2249_test.go ma2249_stock_test.go ma2259_test.go ma2259_stock_test.go ma2275_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2275(SparseTileExactOracle|NativeSQLiteSketchExact)|MA2249(ExactSketchStreaming|NativeReleaseSketchStreaming)|MA2259(ExactSinglePartFeatures|ReleaseMemberFeatures)|B7(FeaturesDeterministic|OptimizeMultiBase)|DF82GraphRepresentationRoots|DF83PresetFirstCoding|DF45ProducerIdentity)$' -count=1 -timeout=225s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" -eq 11
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2275SparseTileExactOracle|MA2249ExactSketchStreaming|MA2259ExactSinglePartFeatures|B7(FeaturesDeterministic|OptimizeMultiBase)|DF82GraphRepresentationRoots|DF83PresetFirstCoding)$' -count=1 -timeout=240s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" -eq 7
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit
