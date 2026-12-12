#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2385/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2385/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for n in 2375 2377 2379; do test "$(cat ma$n/run.exit)" = 0; done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2385/src/; done
rm -f ma2385/src/zeros3.go
cp "$base/zeros3.go" ma2385/src/
patch --batch --fuzz=0 -d ma2385/src -p1 <ma2377/df84-85-remote-follow-ons.patch
test "$(git hash-object ma2385/src/zeros3.go)" = 88807f85719f326529a6f1edcbcacbacc1a98e98
python3 ma2385/generate.py ma2385/src/zeros3.go
python3 ma2385/generate-test.py ma2375/ma2375_test.go ma2379/ma2379_test.go ma2385/src/ma2385_direct_test.go ma2385/src/ma2385_signed_test.go
gofmt -w ma2385/src/zeros3.go ma2385/src/{ma2385_direct_test,ma2385_signed_test}.go
cp ma2385/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2385/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2385/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2385/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2385/src/zeros3.go || [[ $? == 1 ]]) >ma2385/df84-85-remote-follow-ons-plus-bundle-prefetch.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2385/df84-85-remote-follow-ons-plus-bundle-prefetch.patch
cmp "$tmp/zeros3.go" ma2385/src/zeros3.go
cd ma2385/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2385_direct_test.go ma2385_signed_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2385(PrefetchGroupPressure|SignedBundleMemberBoundary)|DF23(RemoteSpanRaw|RemoteSpanBlocked|NativeRemoteSpans)|DF33RemoteIndexCitedDict|DF85SmallPackMerge|DF45ProducerIdentity)$' -count=1 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2385(PrefetchGroupPressure|SignedBundleMemberBoundary)|DF23RemoteSpanBlocked|DF33RemoteIndexCitedDict)$' -count=1 -timeout=200s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
