#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2302/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma2302/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2297/run.exit)" = 0
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2302/src/; done
rm -f ma2302/src/zeros3.go
cp "$base/zeros3.go" ma2302/src/
for qualified in ma2286 ma2291 ma2293;do test "$(cat "$qualified/run.exit")" = 0;done
python3 ma2286/generate.py ma2302/src/zeros3.go
python3 ma2291/generate.py ma2302/src/zeros3.go ma2302/src/ma2291_stock_test.go
python3 ma2293/generate.py ma2302/src/zeros3.go
cp ma2286/ma2286_test.go ma2291/ma2291_test.go ma2302/src/
gofmt -w ma2302/src/{zeros3.go,ma2286_test.go,ma2291_test.go,ma2291_stock_test.go}
cp ma2302/src/zeros3.go "$tmp/unstamped.go"
launcher="$(bash run-tools/pinned-producer-df82-83-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
ln -s "$launcher" "$tmp/producer-launcher"
(cd ma2302/src; ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2302/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2302/src/zeros3.go) <(normalize "$tmp/unstamped.go")
for name in zeros3.go; do
 (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2302/src/$name" || [[ $? == 1 ]])
done >ma2302/df82-83-exact-staging-allocation-bundle.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2302/df82-83-exact-staging-allocation-bundle.patch
for name in zeros3.go; do cmp "$tmp/$name" "ma2302/src/$name"; done
cd ma2302/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2286_test.go ma2291_test.go ma2291_stock_test.go);$GOMAXPROCS"
tests='^Test(MA2286WriterLifetime|MA2291ContextPartitionExact|DF83CompressOnlyPassYieldsToForeground|C13PresetPackAdmissionAndReopen|DF23NativePricedByDeflate|DF83PresetFirstCoding|FB05StageCheckpointCancelsLargePack|P3_RepackPipelineWritesIdenticalPacks|DF83OptionalFanoutPolicy|C13PresetPackPublication|DF23NativeColdRoundTrip|DF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=260s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" -eq 12
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2286WriterLifetime|MA2291ContextPartitionExact|DF23NativePricedByDeflate|FB05StageCheckpointCancelsLargePack|P3_RepackPipelineWritesIdenticalPacks|DF83OptionalFanoutPolicy|C13PresetPackPublication|DF23NativeColdRoundTrip)$' -count=1 -timeout=230s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" -eq 8
run_phase pipeline-recovery ../raw/pipeline-recovery.log go test -race -short -v -run '^TestP3_RepackCrashPointsWithPipelinedStaging$/^workers=4$/^(first_record_appended|inside_the_second_window|before_obsolete_removal)$' -count=1 -timeout=210s
test "$(grep -c '^    --- PASS: TestP3_RepackCrashPointsWithPipelinedStaging/workers=4/' ../raw/pipeline-recovery.log)" -eq 3

for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit
