#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2249/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma2249/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2249/src/; done
rm -f ma2249/src/zeros3.go
cp "$base/zeros3.go" ma2249/src/
python3 ma2249/generate.py ma2249/src/zeros3.go ma2249/src/ma2249_stock_test.go
cp ma2249/ma2249_test.go ma2249/src/
gofmt -w ma2249/src/{zeros3.go,ma2249_test.go,ma2249_stock_test.go}
cp ma2249/src/zeros3.go "$tmp/unstamped.go"
launcher="$(bash ma2110/pinned-producer-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
ln -s "$launcher" "$tmp/producer-launcher"
(cd ma2249/src; ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2249/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma2249/src/zeros3.go) <(normalize "$tmp/unstamped.go")
for name in zeros3.go; do
 (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2249/src/$name" || [[ $? == 1 ]])
done >ma2249/df81-similarity-direct-window-stream.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2249/df81-similarity-direct-window-stream.patch
for name in zeros3.go; do cmp "$tmp/$name" "ma2249/src/$name"; done
cd ma2249/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2249_test.go ma2249_stock_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2249(ExactSketchStreaming|NativeReleaseSketchStreaming)|P8SketchSlicedEqualsSequential|DF28RSIndexExact|AuthoritySimilarity(RunLookup|Stage|Refresh|RebuildAfterIndexLoss)|DF45ProducerIdentity)$' -count=1 -timeout=225s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" -eq 9
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2249ExactSketchStreaming|P8SketchSlicedEqualsSequential|DF28RSIndexExact|AuthoritySimilarity(RunLookup|Stage|Refresh|RebuildAfterIndexLoss))$' -count=1 -timeout=240s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" -eq 7
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit
