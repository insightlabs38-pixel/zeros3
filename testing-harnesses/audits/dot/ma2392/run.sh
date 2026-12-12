#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2392/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2392/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for n in 2377 2380 2384 2385 2390 2391; do test "$(cat ma$n/run.exit)" = 0; done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2392/src/; done
rm -f ma2392/src/zeros3.go
cp "$base/zeros3.go" ma2392/src/
patch --batch --fuzz=0 -d ma2392/src -p1 <ma2377/df84-85-remote-follow-ons.patch
test "$(git hash-object ma2392/src/zeros3.go)" = 88807f85719f326529a6f1edcbcacbacc1a98e98
for n in 2380 2384 2385 2390 2391; do python3 ma$n/generate.py ma2392/src/zeros3.go; done
cp ma2380/ma2380_test.go ma2368/ma2368_test.go ma2392/src/
python3 ma2384/generate-test.py ma2374/ma2374_test.go ma2392/src/ma2384_test.go
python3 ma2385/generate-test.py ma2375/ma2375_test.go ma2379/ma2379_test.go ma2392/src/ma2385_direct_test.go ma2392/src/ma2385_signed_test.go
python3 ma2390/generate-test.py ma2381/ma2381_test.go ma2392/src/ma2390_test.go
gofmt -w ma2392/src/zeros3.go ma2392/src/ma{2380,2368,2384,2385_direct,2385_signed,2390}_test.go
cp ma2392/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2392/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2392/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2392/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2392/src/zeros3.go || [[ $? == 1 ]]) >ma2392/df84-85-validated-follow-ons.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2392/df84-85-validated-follow-ons.patch
cmp "$tmp/zeros3.go" ma2392/src/zeros3.go
cd ma2392/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma{2380,2368,2384,2385_direct,2385_signed,2390}_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA(2368MetadataThreshold|2380RemoteSpanDescriptorLifecycle|2384PipelinedClientReturn|2385(PrefetchGroupPressure|SignedBundleMemberBoundary)|2390QuietPriceRefresh)|DF(45ProducerIdentity|84WinPoolConcurrent|85(MergeRunSelection|SmallPackMerge)|23NativeRemoteSpans))$' -count=1 -timeout=240s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA(2380RemoteSpanDescriptorLifecycle|2384PipelinedClientReturn|2385(PrefetchGroupPressure|SignedBundleMemberBoundary)|2390QuietPriceRefresh)|DF85SmallPackMerge)$' -count=1 -timeout=220s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
