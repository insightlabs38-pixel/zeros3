#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2377/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2377/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for n in 2368 2367 2370 2371; do test "$(cat ma$n/run.exit)" = 0; done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2377/src/; done
rm -f ma2377/src/zeros3.go
cp "$base/zeros3.go" ma2377/src/
for n in 2357 2368 2367 2370; do python3 ma$n/generate.py ma2377/src/zeros3.go; done
cp ma2368/ma2368_test.go ma2377/src/
cp ma2357/ma2357_test.go ma2377/src/
python3 ma2367/generate-test.py ma2361/ma2361_test.go ma2377/src/ma2367_test.go
python3 ma2371/generate-test.py ma2361/ma2361_test.go ma2377/src/ma2371_test.go
python3 ma2370/generate-test.py ma2318/ma2318_test.go ma2377/src/ma2370_test.go
gofmt -w ma2377/src/{zeros3.go,ma2357_test.go,ma2367_test.go,ma2368_test.go,ma2370_test.go,ma2371_test.go}
cp ma2377/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2377/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2377/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2377/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2377/src/zeros3.go || [[ $? == 1 ]]) >ma2377/df84-85-remote-follow-ons.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2377/df84-85-remote-follow-ons.patch
cmp "$tmp/zeros3.go" ma2377/src/zeros3.go
cd ma2377/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2357_test.go ma2367_test.go ma2368_test.go ma2370_test.go ma2371_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(DF(84(WinPool|WinPoolConcurrent|FrameSumsMemo|RetainedEnvelopeChecked)|85(SmallSegmentRent|RentSurvivesRestart|SmallPackMerge|MergeRunSelection|IdleGateWakesWhenDue)|23(RemoteSpanRaw|RemoteSpanBlocked|DiskCacheRestart)|33RemoteIndexCitedDict|45ProducerIdentity)|MA(2357MixedMetadataOffload|2367PlacementReleasesRetiredMetadata|2368MetadataThreshold|2370WholeSidecar|2371FullPlacementRetention))$' -count=1 -timeout=240s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF(84WinPoolConcurrent|85SmallPackMerge|23DiskCacheRestart)|MA(2367PlacementReleasesRetiredMetadata|2368MetadataThreshold|2371FullPlacementRetention))$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
