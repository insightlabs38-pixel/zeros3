#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2317/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma2317/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat lr716/run.exit)" = 0
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2317/src/; done
rm -f ma2317/src/zeros3.go
cp "$base/zeros3.go" ma2317/src/
python3 ma2317/generate.py ma2317/src/zeros3.go
cp ma2317/ma2317_test.go ma2317/src/
gofmt -w ma2317/src/{zeros3.go,ma2317_test.go}
cp ma2317/src/zeros3.go "$tmp/unstamped.go"
launcher="$(bash run-tools/pinned-producer-df82-83-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
ln -s "$launcher" "$tmp/producer-launcher"
(cd ma2317/src; ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2317/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2317/src/zeros3.go) <(normalize "$tmp/unstamped.go")
for name in zeros3.go; do
 (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2317/src/$name" || [[ $? == 1 ]])
done >ma2317/df82-83-verified-remote-slice-cache.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2317/df82-83-verified-remote-slice-cache.patch
for name in zeros3.go; do cmp "$tmp/$name" "ma2317/src/$name"; done
cd ma2317/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2317_test.go);$GOMAXPROCS"
baseTests='^Test(DF23RemoteSpanRaw|DF23NativeColdRoundTrip|DF45ProducerIdentity|P1C_ReadersNeverSeeMissingOffsetsAcrossSeal)$'
if [ -s ../raw/focus-base.engine ] && [ "$(cat ../raw/focus-base.engine)" = "$(git hash-object zeros3.go)" ] &&
   [ "$(grep -Ec '^--- PASS: Test(DF23RemoteSpanRaw|DF23NativeColdRoundTrip|DF45ProducerIdentity|P1C_ReadersNeverSeeMissingOffsetsAcrossSeal) ' ../raw/focus-base.log)" -eq 4 ]; then
 echo "Reused four separately passing tests from matching engine"
else
 run_phase focus-base ../raw/focus-base.log go test -short -v -run "$baseTests" -count=1 -timeout=350s
 test "$(grep -c '^--- PASS: Test' ../raw/focus-base.log)" -eq 4
 git hash-object zeros3.go >../raw/focus-base.engine
fi
run_phase lifecycle ../raw/lifecycle.log go test -short -v -run '^TestMA2317VerifiedSpanLifecycle$' -count=1 -timeout=350s
test "$(grep -c '^--- PASS: Test' ../raw/lifecycle.log)" -eq 1
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2317VerifiedSpanLifecycle|DF23RemoteSpanRaw|P1C_ReadersNeverSeeMissingOffsetsAcrossSeal)$' -count=1 -timeout=350s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" -eq 3
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit
